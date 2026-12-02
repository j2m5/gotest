package db_test

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/db"
	"gotest/internal/middleware"
	"gotest/internal/outpost"
	"gotest/internal/seed"
	"gotest/tests/testenv"
)

func TestOutpostBrowserSharedCapture(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	planet := planetID(t, ctx, s, "manaan")
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT id FROM factions WHERE code='sith_empire') WHERE code='manaan'`)
	for _, dir := range []string{"republic-manaan", "manaan-outposts"} {
		if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", dir)); err != nil {
			t.Fatal(err)
		}
	}
	var post, guard int
	if err := s.pool.QueryRow(ctx, `SELECT o.id,s.id FROM outposts o JOIN outpost_garrisons g ON g.outpost_id=o.id
 JOIN factions f ON f.id=g.faction_id JOIN npc_spawns s ON s.location_npc_id=g.location_npc_id
 WHERE o.location_id=$1 AND f.code='sith_empire' AND s.slot=1`, location).Scan(&post, &guard); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=CASE id WHEN 1 THEN 2 ELSE 3 END WHERE id IN (1,2)`)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id IN(2,3)`, location)
	mustExec(t, ctx, s, `UPDATE outposts SET max_hp=30 WHERE id=$1`, post)
	mustExec(t, ctx, s, `SELECT grant_starting_weapon(2); SELECT grant_starting_weapon(3);
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c
 JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id IN(2,3) ON CONFLICT DO NOTHING`)
	primaryToken, allyToken := strings.Repeat("a", 64), strings.Repeat("b", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(primaryToken))
	repositoryActor(t, ctx, s, 2, auth.TokenDigest(allyToken))
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(handler)
	defer server.Close()
	testCtx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()
	workerCtx, stop := context.WithCancel(testCtx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		outpost.DeliverRewards(workerCtx, db.NewOutpostRepository(s.pool), slog.Default())
	}()
	defer func() { stop(); <-done }()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(testCtx, browser, profile, filepath.Join("..", "frontend", "outpost.browser.mjs"),
		server.URL, browser, profile, middleware.SessionCookie, primaryToken, strconv.Itoa(planet), strconv.Itoa(location),
		strconv.Itoa(post), strconv.Itoa(guard), allyToken, "3", strconv.Itoa(basicAbilityID(t, ctx, s, 2)))
	if err != nil {
		t.Fatalf("outpost browser: %v\n%s", err, output)
	}
	var captured, served, paid, pve, damage int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL),
 (SELECT count(*) FROM battles WHERE status='surrendered'),(SELECT count(*) FROM outpost_rewards WHERE delivered_at IS NOT NULL),
 (SELECT count(*) FROM wallet_entries WHERE source='pve'),(SELECT COALESCE(sum(damage),0) FROM outpost_guard_battles)`).Scan(&captured, &served, &paid, &pve, &damage); err != nil {
		t.Fatal(err)
	}
	if captured != 1 || served != 1 || paid != 2 || pve != 0 || damage < 1 {
		t.Fatalf("captures/surrenders/payments/pve/guard damage=%d/%d/%d/%d/%d", captured, served, paid, pve, damage)
	}
}
