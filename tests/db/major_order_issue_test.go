package db_test

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"gotest/internal/db"
	"gotest/internal/seed"
)

func TestManaanMajorOrderIssuance(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	dir := filepath.Join("..", "..", "operations", "imperial-manaan")
	var orders int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM major_orders`).Scan(&orders); err != nil || orders != 0 {
		t.Fatalf("ordinary seeds issued an order: %d, %v", orders, err)
	}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT id FROM factions WHERE code='galactic_republic') WHERE code='manaan'`)
	if _, err := seed.Run(ctx, s.pool, dir); err == nil {
		t.Fatal("pilot must start on neutral Manaan")
	}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=NULL WHERE code='manaan'`)
	issue := func() {
		t.Helper()
		if _, err := seed.Run(ctx, s.pool, dir); err != nil {
			t.Fatal(err)
		}
	}
	issue()
	var faction, planet, area string
	var goal int
	var start, end time.Time
	err := s.pool.QueryRow(ctx, `SELECT f.code,p.code,l.code,o.required_victories,o.starts_at,o.ends_at
		FROM major_orders o JOIN planets p ON p.id=o.planet_id JOIN locations l ON l.id=o.location_id JOIN factions f ON f.id=o.faction_id
		WHERE o.code='imperial_manaan_landing' AND o.completed_at IS NULL AND p.controlling_faction_id IS NULL`).Scan(&faction, &planet, &area, &goal, &start, &end)
	if err != nil || faction != "sith_empire" || planet != "manaan" || area != "outer_platform_landing" || goal != 12 || end.Sub(start) != 7*24*time.Hour {
		t.Fatalf("unexpected pilot: %s %s %s %d %v..%v, %v", faction, planet, area, goal, start, end, err)
	}
	issue()
	var same bool
	err = s.pool.QueryRow(ctx, `SELECT count(*)=1 AND bool_and(starts_at=$1 AND ends_at=$2) FROM major_orders`, start, end).Scan(&same)
	if err != nil || !same {
		t.Fatalf("reissuing changed the deadline or added another order: %v", err)
	}
}

func TestManaanMajorOrderSoloCampaign(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	issuer := filepath.Join("..", "..", "operations", "imperial-manaan")
	if _, err := seed.Run(ctx, s.pool, issuer); err != nil {
		t.Fatal(err)
	}
	var orderID, landingID int
	if err := s.pool.QueryRow(ctx, `SELECT id, location_id FROM major_orders WHERE code='imperial_manaan_landing'`).Scan(&orderID, &landingID); err != nil {
		t.Fatal(err)
	}
	worlds := db.NewWorldRepository(s.pool)
	for win := 1; win <= 12; win++ {
		f := majorOrderEncounter(t, s, ctx, 1, landingID, 0, "landing-"+strconv.Itoa(win))
		winMajorOrderEncounter(t, f, "win")
		assertMajorOrderOutcome(t, s, ctx, orderID, win, win == 12)
		nav, err := worlds.Navigation(ctx, f.actor, 1)
		if err != nil {
			t.Fatal(err)
		}
		if nav.MajorOrder == nil || nav.MajorOrder.Victories != win || nav.ReturnRequired {
			t.Fatalf("navigation after victory %d: %+v", win, nav)
		}
		wantStatus, wantReason := "active", "major_order"
		if win == 12 {
			wantStatus, wantReason = "completed", "available"
		}
		if nav.MajorOrder.Status != wantStatus {
			t.Fatalf("victory %d: status %q, want %q", win, nav.MajorOrder.Status, wantStatus)
		}
		var reason string
		for _, dest := range nav.Destinations {
			if dest.PlanetID == nav.MajorOrder.PlanetID && dest.CanTravel {
				reason = dest.Reason
				break
			}
		}
		if reason != wantReason {
			t.Fatalf("victory %d: travel reason %q, want %q", win, reason, wantReason)
		}
		// Advance only this test NPC's respawn clock between ordinary battles.
		if win < 12 {
			mustExec(t, ctx, s, `UPDATE npc_spawns SET respawn_at=clock_timestamp() WHERE id=$1`, f.in.NPCSpawnID)
			mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0, EXTRACT(EPOCH FROM
				GREATEST(c.global_cooldown_ready_at, a.ready_at) - clock_timestamp())))
				FROM characters c JOIN character_abilities a ON a.character_id=c.id
				WHERE c.id=$1 AND a.ability_id=$2`, f.in.CharacterID, f.abilityID)
		}
	}
	if _, err := seed.Run(ctx, s.pool, issuer); err != nil {
		t.Fatal(err)
	}
	assertMajorOrderOutcome(t, s, ctx, orderID, 12, true)
}
