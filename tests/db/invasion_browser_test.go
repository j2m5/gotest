package db_test

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/middleware"
	"gotest/internal/seed"
	"gotest/tests/testenv"
)

func TestInvasionBrowserFlow(t *testing.T)    { runInvasionBrowser(t, "active") }
func TestInvasionExpiryBrowser(t *testing.T)  { runInvasionBrowser(t, "expiry") }
func TestInvasionCaptureBrowser(t *testing.T) { runInvasionBrowser(t, "capture") }

func runInvasionBrowser(t *testing.T, scenario string) {
	browser := testenv.Browser(t)
	s, ctx := characterTestStorage(t, true)
	landing := locationAt(t, ctx, s, "manaan", 1)
	issueVictoryOrder(t, s, ctx, "browser_previous", 1, landing, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	winMajorOrderEncounter(t, majorOrderEncounter(t, s, ctx, 1, landing, 0, "browser-previous-start"), "browser-previous-win")
	issueVictoryOrder(t, s, ctx, "browser_unrelated", 2, locationAt(t, ctx, s, "tatooine", 1), 12, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	issuer := filepath.Join("..", "..", "operations", "republic-manaan")
	if scenario == "expiry" {
		raw, err := os.ReadFile(filepath.Join(issuer, "01_issue.sql"))
		if err != nil {
			t.Fatal(err)
		}
		issuer = t.TempDir()
		if err := os.WriteFile(filepath.Join(issuer, "01_issue.sql"), []byte(strings.ReplaceAll(string(raw), "168 hours", "8 seconds")), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := seed.Run(ctx, s.pool, issuer); err != nil {
		t.Fatal(err)
	}
	var planetID, locationID, attackerNPC, defenderNPC int
	if err := s.pool.QueryRow(ctx, `SELECT i.planet_id,i.location_id,a.id,d.id FROM planet_invasions i JOIN npc_spawns a ON a.location_npc_id=i.attacker_target_id AND a.slot=1 JOIN npc_spawns d ON d.location_npc_id=i.defender_target_id AND d.slot=1 WHERE i.code='republic_manaan_counteroffensive'`).Scan(&planetID, &locationID, &attackerNPC, &defenderNPC); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1;
 UPDATE characters SET level=50,experience=(SELECT experience_required FROM levels WHERE level=50),hp=10000,hp_current=10000,mp_current=mp WHERE id IN (1,2);
 SELECT grant_starting_weapon(1); SELECT grant_starting_weapon(2);
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id IN (1,2) ON CONFLICT DO NOTHING`)
	attackerAbility, defenderAbility := basicAbilityID(t, ctx, s, 2), basicAbilityID(t, ctx, s, 1)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000,cooldown_ms=0 WHERE id IN ($1,$2)`, attackerAbility, defenderAbility)
	if scenario == "capture" {
		f := invasionFixture{s: s, ctx: ctx, location: locationID, attackSpawn: attackerNPC, defendSpawn: defenderNPC}
		for i := range 11 {
			mustExec(t, ctx, s, `UPDATE characters SET global_cooldown_ready_at=NULL,mp_current=mp WHERE id=2`)
			// Existing encounter helpers exercise ordinary rewards and durable receipts.
			mustExec(t, ctx, s, `UPDATE npc_spawns SET respawn_at=NOW()-interval '1 second' WHERE id=$1`, attackerNPC)
			g := f.start(t, 2, attackerNPC, "browser-setup-"+strconv.Itoa(i))
			winMajorOrderEncounter(t, g, "browser-setup-win-"+strconv.Itoa(i))
		}
		mustExec(t, ctx, s, `UPDATE npc_spawns SET respawn_at=NOW()-interval '1 second' WHERE id=$1`, attackerNPC)
	}
	mustExec(t, ctx, s, `UPDATE characters c SET location_id=(SELECT l.id FROM locations l JOIN planets p ON p.id=l.planet_id WHERE p.core_faction_id=c.faction_id ORDER BY l.position LIMIT 1) WHERE c.id IN (1,2); UPDATE users SET character_id=2 WHERE id=1`)
	token := strings.Repeat("c", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(handler)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "invasion.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token, strconv.Itoa(planetID), strconv.Itoa(locationID), strconv.Itoa(attackerNPC), strconv.Itoa(defenderNPC), strconv.Itoa(attackerAbility), strconv.Itoa(defenderAbility), scenario)
	if err != nil {
		t.Fatalf("invasion browser: %v\n%s", err, output)
	}
	if scenario == "capture" {
		if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", "republic-manaan")); err != nil {
			t.Fatal(err)
		}
		var intact bool
		if err := s.pool.QueryRow(ctx, `SELECT i.progress=12 AND i.captured_at IS NOT NULL AND p.controlling_faction_id=i.attacker_faction_id
 AND (SELECT count(*) FROM invasion_victories WHERE invasion_id=i.id)=12
 AND (SELECT count(*) FROM planet_invasions)=1
 FROM planet_invasions i JOIN planets p ON p.id=i.planet_id WHERE i.code='republic_manaan_counteroffensive'`).Scan(&intact); err != nil || !intact {
			t.Fatalf("reissuing captured invasion changed ownership, progress or receipts: %v", err)
		}
	}
}
