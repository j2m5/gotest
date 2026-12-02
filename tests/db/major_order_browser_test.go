package db_test

import (
	"context"
	"net/http/httptest"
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

func TestMajorOrderBrowserFlow(t *testing.T) {
	runMajorOrderBrowser(t, "active")
}

func TestMajorOrderExpiryBrowser(t *testing.T) {
	runMajorOrderBrowser(t, "expiry")
}

func TestMajorOrderCaptureBrowser(t *testing.T) {
	runMajorOrderBrowser(t, "capture")
}

func runMajorOrderBrowser(t *testing.T, scenario string) {
	t.Helper()
	browser := testenv.Browser(t)
	s, ctx := characterTestStorage(t, true)
	_, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", "imperial-manaan"))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=1 WHERE id=1;
	 UPDATE characters SET level=50,experience=(SELECT experience_required FROM levels WHERE level=50),hp=10000,hp_current=10000,mp_current=mp WHERE id=1;
	 SELECT grant_starting_weapon(1);
	 INSERT INTO character_abilities(character_id,ability_id) SELECT 1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=1 ON CONFLICT DO NOTHING`)
	abilityID := basicAbilityID(t, ctx, s, 1)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, abilityID)
	var planetID, locationID, npcID int
	if err := s.pool.QueryRow(ctx, `SELECT o.planet_id,o.location_id,sp.id FROM major_orders o JOIN location_npcs n ON n.location_id=o.location_id JOIN npc_spawns sp ON sp.location_npc_id=n.id WHERE sp.slot=1 ORDER BY n.id LIMIT 1`).Scan(&planetID, &locationID, &npcID); err != nil {
		t.Fatal(err)
	}
	// A different account wins the encounter: the observer must read a truly
	// shared faction counter without changing their selected character.
	var allyID int
	if err := s.pool.QueryRow(ctx, `INSERT INTO characters(user_id,faction_id,class_id,name) SELECT 2,faction_id,id,'Imperial ally' FROM classes WHERE code='sith_warrior' RETURNING id`).Scan(&allyID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=$1 WHERE id=2`, allyID)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$2,level=50,experience=(SELECT experience_required FROM levels WHERE level=50),hp=10000,hp_current=10000,mp_current=mp WHERE id=$1`, allyID, locationID)
	mustExec(t, ctx, s, `SELECT grant_starting_weapon($1)`, allyID)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT $1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=$1 ON CONFLICT DO NOTHING`, allyID)
	token := strings.Repeat("a", 64)
	allyToken := strings.Repeat("b", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	repositoryActor(t, ctx, s, 2, auth.TokenDigest(allyToken))
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	if scenario == "expiry" {
		// A distinct disposable operation keeps the real pilot's immutable
		// seven-day terms intact while exercising the visible deadline refresh.
		mustExec(t, ctx, s, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
		 SELECT 'browser_expiry','Короткий приказ',faction_id,planet_id,location_id,12,clock_timestamp(),clock_timestamp()+interval '8 seconds' FROM major_orders WHERE code='imperial_manaan_landing'`)
	} else if scenario == "capture" {
		// One legitimate final victory exercises capture without replaying the
		// twelve-win pilot in a browser or fabricating reward ledger entries.
		mustExec(t, ctx, s, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
		 SELECT 'browser_capture','Закрепление плацдарма',faction_id,planet_id,location_id,1,clock_timestamp(),clock_timestamp()+interval '1 hour' FROM major_orders WHERE code='imperial_manaan_landing'`)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "major-order.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token,
		strconv.Itoa(planetID), strconv.Itoa(locationID), strconv.Itoa(npcID), strconv.Itoa(abilityID), allyToken, scenario)
	if err != nil {
		t.Fatalf("major order browser: %v\n%s", err, output)
	}
	var victories int
	want := 1
	if scenario == "expiry" {
		want = 0
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM major_order_victories`).Scan(&victories); err != nil || victories != want {
		t.Fatalf("browser victory contribution=%d: %v", victories, err)
	}
}
