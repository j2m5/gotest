package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/world"
)

type invasionAccessFixture struct {
	s                                                                     *testStorage
	ctx                                                                   context.Context
	service                                                               *world.Service
	actor                                                                 character.Actor
	planet, landing, other, start, invasion, attackerSpawn, defenderSpawn int
}

func invasionAccessSetup(t *testing.T, end string) invasionAccessFixture {
	t.Helper()
	s, ctx, service, actor, _ := travelFixture(t)
	f := invasionAccessFixture{s: s, ctx: ctx, service: service, actor: actor}
	f.planet = planetID(t, ctx, s, "manaan")
	if err := s.pool.QueryRow(ctx, `SELECT min(id),max(id) FROM locations WHERE planet_id=$1`, f.planet).Scan(&f.landing, &f.other); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE id=$1`, f.planet)
	placements := make([]int, 2)
	for i, code := range []string{"invasion_imperial_garrison", "invasion_republic_landing"} {
		var template int
		if err := s.pool.QueryRow(ctx, `INSERT INTO npc_templates(code,name,kind) VALUES($1,$2,'humanoid') RETURNING id`, code, []string{"Imperial garrison", "Republic landing"}[i]).Scan(&template); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank) VALUES($1,$2,$3,$4,1,'normal') RETURNING id`, f.landing, template, code, 90+i).Scan(&placements[i]); err != nil {
			t.Fatal(err)
		}
		spawn := &f.attackerSpawn
		if i == 1 {
			spawn = &f.defenderSpawn
		}
		if err := s.pool.QueryRow(ctx, `INSERT INTO npc_spawns(location_npc_id,slot) VALUES($1,1) RETURNING id`, placements[i]).Scan(spawn); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.pool.QueryRow(ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,progress,required_progress,starts_at,ends_at)
	 SELECT 'test_invasion','Manaan invasion',$1,$2,(SELECT faction_id FROM characters WHERE id=2),(SELECT faction_id FROM characters WHERE id=1),$3,$4,0,12,clock_timestamp()-interval '1 hour',clock_timestamp()+$5::interval RETURNING id`, f.planet, f.landing, placements[0], placements[1], end).Scan(&f.invasion); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	if err := s.pool.QueryRow(ctx, `SELECT location_id FROM characters WHERE id=2`).Scan(&f.start); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestInvasionGrantsOccupiedWorldAndProjectsBothSides(t *testing.T) {
	f := invasionAccessSetup(t, "1 hour")
	nav, err := f.service.Navigation(f.ctx, f.actor, 2)
	if err != nil || nav.Invasion == nil || nav.Invasion.Role != "attacker" || nav.Invasion.TargetName != "Imperial garrison" || nav.Invasion.Status != "active" || nav.Invasion.RequiredProgress != 12 || nav.Invasion.Progress != 0 {
		t.Fatalf("attacker navigation: %+v %v", nav, err)
	}
	for _, d := range nav.Destinations {
		if d.PlanetID == f.planet && (!d.CanTravel || d.Reason != "invasion") {
			t.Fatalf("invasion access: %+v", d)
		}
	}
	moved, err := f.service.Travel(f.ctx, f.actor, world.TravelInput{CharacterID: 2, PlanetID: f.planet, FromLocationID: f.start})
	if err != nil || moved.ReturnedHome || moved.Position.Planet.ControllingFaction.ID != nav.Invasion.Defender.ID {
		t.Fatalf("occupied target travel: %+v %v", moved, err)
	}
	locations, err := f.service.Locations(f.ctx, f.actor, 2, f.planet)
	if err != nil || locations.ReturnRequired || len(locations.Locations) < 2 {
		t.Fatalf("invasion locations: %+v %v", locations, err)
	}
	moved, err = f.service.Move(f.ctx, f.actor, world.MoveInput{CharacterID: 2, LocationID: f.other, FromLocationID: moved.Position.Location.ID})
	if err != nil || moved.Position.Location.ID != f.other || moved.ReturnedHome {
		t.Fatalf("whole target access: %+v %v", moved, err)
	}
	if _, err = db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 2, f.other); err != nil {
		t.Fatalf("ordinary target encounters: %v", err)
	}
	if _, err = f.service.Travel(f.ctx, f.actor, world.TravelInput{CharacterID: 2, PlanetID: planetID(t, f.ctx, f.s, "dromund_kaas"), FromLocationID: f.other}); !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("enemy core granted: %v", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=1 WHERE id=1`)
	if _, err = f.service.Navigation(f.ctx, f.actor, 2); !errors.Is(err, world.ErrCharacterChanged) {
		t.Fatalf("stale selected attacker: %v", err)
	}
	nav, err = f.service.Navigation(f.ctx, f.actor, 1)
	if err != nil || nav.Invasion == nil || nav.Invasion.Role != "defender" || nav.Invasion.TargetName != "Republic landing" {
		t.Fatalf("defender navigation: %+v %v", nav, err)
	}
	for _, d := range nav.Destinations {
		if d.PlanetID == f.planet && (!d.CanTravel || d.Reason != "available") {
			t.Fatalf("owner ordinary access: %+v", d)
		}
	}
}

func TestInvasionEnemyPlacementsAndExpiry(t *testing.T) {
	f := invasionAccessSetup(t, "2 seconds")
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$1 WHERE id IN(1,2)`, f.landing)
	list, err := db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 2, f.landing)
	if err != nil {
		t.Fatal(err)
	}
	attackerSeen, ordinarySeen := false, false
	for _, n := range list.NPCs {
		if n.ID == f.defenderSpawn {
			t.Fatal("attacker saw friendly landing")
		}
		if n.ID == f.attackerSpawn {
			attackerSeen = true
		} else {
			ordinarySeen = true
		}
	}
	if !attackerSeen || !ordinarySeen {
		t.Fatalf("attacker targets: %+v", list)
	}
	in := combat.StartInput{CharacterID: 2, LocationID: f.landing, NPCSpawnID: f.defenderSpawn, Key: "forged-friendly"}
	_, err = combatTransaction(f.ctx, f.s, func(tx pgx.Tx) (*combat.Change, error) {
		return db.NewCombatRepository(f.s.pool).StartInTx(f.ctx, tx, f.actor, in, combat.NPCStats{HP: 200})
	})
	if !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatalf("friendly target start: %v", err)
	}
	in.NPCSpawnID = f.attackerSpawn
	in.Key = "attacker-enemy"
	started := startBattle(t, f.ctx, f.s, f.actor, in)
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=1 WHERE id=1`)
	list, err = db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 1, f.landing)
	if err != nil {
		t.Fatal(err)
	}
	defenderSeen := false
	for _, n := range list.NPCs {
		if n.ID == f.attackerSpawn {
			t.Fatal("defender saw friendly garrison")
		}
		if n.ID == f.defenderSpawn {
			defenderSeen = true
		}
	}
	if !defenderSeen {
		t.Fatal("defender enemy missing")
	}
	mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM planet_invasions WHERE id=$1`, f.invasion)
	list, err = db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 1, f.landing)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range list.NPCs {
		if n.ID == f.attackerSpawn || n.ID == f.defenderSpawn {
			t.Fatalf("owner saw expired operation target: %+v", n)
		}
	}
	ownerInput := combat.StartInput{CharacterID: 1, LocationID: f.landing, NPCSpawnID: f.defenderSpawn, Key: "expired-owner"}
	_, err = combatTransaction(f.ctx, f.s, func(tx pgx.Tx) (*combat.Change, error) {
		return db.NewCombatRepository(f.s.pool).StartInTx(f.ctx, tx, f.actor, ownerInput, combat.NPCStats{HP: 200})
	})
	if !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatalf("owner stale target start: %v", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=2 WHERE id=1`)
	replay := startBattle(t, f.ctx, f.s, f.actor, in)
	if !replay.Replayed || replay.Battle.ID != started.Battle.ID {
		t.Fatal("expiry invalidated existing battle replay")
	}
	mustExec(t, f.ctx, f.s, `UPDATE battles SET status='retreated',ended_at=clock_timestamp() WHERE id=$1`, started.Battle.ID)
	if _, err = db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 2, f.landing); !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("expired attacker list: %v", err)
	}
	in.Key = "expired-attacker"
	_, err = combatTransaction(f.ctx, f.s, func(tx pgx.Tx) (*combat.Change, error) {
		return db.NewCombatRepository(f.s.pool).StartInTx(f.ctx, tx, f.actor, in, combat.NPCStats{HP: 200})
	})
	if !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("expired attacker start: %v", err)
	}
	nav, err := f.service.Navigation(f.ctx, f.actor, 2)
	if err != nil || nav.Invasion == nil || nav.Invasion.Status != "repelled" || !nav.ReturnRequired {
		t.Fatalf("expired projection: %+v %v", nav, err)
	}
	locations, err := f.service.Locations(f.ctx, f.actor, 2, f.planet)
	if err != nil || !locations.ReturnRequired {
		t.Fatalf("lost access locations: %+v %v", locations, err)
	}
	returned, err := f.service.Move(f.ctx, f.actor, world.MoveInput{CharacterID: 2, LocationID: f.other, FromLocationID: f.landing})
	if err != nil || !returned.ReturnedHome || returned.Position.Planet.Code != "coruscant" {
		t.Fatalf("attacker expiry return: %+v %v", returned, err)
	}
}

func TestInvasionNavigationLatestStartedAndUnissuedTargets(t *testing.T) {
	f := invasionAccessSetup(t, "-40 minutes")
	// Archived events remain visible, and a future event does not replace the
	// latest started operation for either participating faction.
	mustExec(t, f.ctx, f.s, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,progress,required_progress,starts_at,ends_at)
	 SELECT 'newer_repelled',title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,0,required_progress,clock_timestamp()-interval '30 minutes',clock_timestamp()-interval '1 minute' FROM planet_invasions WHERE id=$1`, f.invasion)
	mustExec(t, f.ctx, f.s, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,progress,required_progress,starts_at,ends_at)
	 SELECT 'future_invasion',title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,0,required_progress,clock_timestamp()+interval '1 hour',clock_timestamp()+interval '2 hours' FROM planet_invasions WHERE id=$1`, f.invasion)
	nav, err := f.service.Navigation(f.ctx, f.actor, 2)
	if err != nil || nav.Invasion == nil || nav.Invasion.Code != "newer_repelled" || nav.Invasion.Status != "repelled" {
		t.Fatalf("latest started invasion: %+v %v", nav, err)
	}
	if _, err = f.service.Travel(f.ctx, f.actor, world.TravelInput{CharacterID: 2, PlanetID: f.planet, FromLocationID: f.start}); !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("archived event reopened access: %v", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=1 WHERE id=1`)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$1 WHERE id=1`, f.landing)
	// Reserved placements never become ordinary encounters, even when a catalog
	// edit leaves one outside every operation's target membership.
	var unissued int
	if err = f.s.pool.QueryRow(f.ctx, `WITH p AS (INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
	 SELECT location_id,npc_template_id,'invasion_unissued',99,level,rank FROM location_npcs WHERE id=(SELECT attacker_target_id FROM planet_invasions WHERE id=$1) RETURNING id)
	 INSERT INTO npc_spawns(location_npc_id,slot) SELECT id,1 FROM p RETURNING id`, f.invasion).Scan(&unissued); err != nil {
		t.Fatal(err)
	}
	list, err := db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 1, f.landing)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range list.NPCs {
		if n.ID == f.attackerSpawn || n.ID == f.defenderSpawn || n.ID == unissued {
			t.Fatalf("stale or unmatched placement visible: %+v", n)
		}
	}
	in := combat.StartInput{CharacterID: 1, LocationID: f.landing, NPCSpawnID: unissued, Key: "unissued-target"}
	_, err = combatTransaction(f.ctx, f.s, func(tx pgx.Tx) (*combat.Change, error) {
		return db.NewCombatRepository(f.s.pool).StartInTx(f.ctx, tx, f.actor, in, combat.NPCStats{HP: 200})
	})
	if !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatalf("unissued target accepted: %v", err)
	}
}

// These checks require real lock contention: checking the deadline before the
// wait would admit travel or a new encounter after the operation has ended.
func TestInvasionExpiryWhileWaiting(t *testing.T) {
	for _, operation := range []string{"travel", "move", "combat", "defender_combat"} {
		t.Run(operation, func(t *testing.T) {
			f := invasionAccessSetup(t, "2 seconds")
			var arrival int
			if err := f.s.pool.QueryRow(f.ctx, `SELECT id FROM locations WHERE planet_id=$1 ORDER BY recommended_level,position,id LIMIT 1`, f.planet).Scan(&arrival); err != nil {
				t.Fatal(err)
			}
			characterID := 2
			spawn := f.attackerSpawn
			if operation == "defender_combat" {
				characterID = 1
				spawn = f.defenderSpawn
				mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=1 WHERE id=1`)
			}
			if operation != "travel" {
				mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$1 WHERE id=$2`, f.landing, characterID)
				f.start = f.landing
			}
			blocker, err := f.s.pool.Begin(f.ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer blocker.Rollback(f.ctx)
			query := `SELECT pg_backend_pid() FROM locations WHERE id=$1 FOR UPDATE`
			locked := arrival
			if operation == "move" {
				locked = f.other
			}
			if operation == "combat" || operation == "defender_combat" {
				query = `SELECT pg_backend_pid() FROM npc_spawns WHERE id=$1 FOR UPDATE`
				locked = spawn
			}
			var pid int
			if err = blocker.QueryRow(f.ctx, query, locked).Scan(&pid); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			var moved *world.TravelResult
			go func() {
				var e error
				switch operation {
				case "travel":
					moved, e = f.service.Travel(f.ctx, f.actor, world.TravelInput{CharacterID: characterID, PlanetID: f.planet, FromLocationID: f.start})
				case "move":
					moved, e = f.service.Move(f.ctx, f.actor, world.MoveInput{CharacterID: characterID, LocationID: f.other, FromLocationID: f.start})
				default:
					_, e = combatTransaction(f.ctx, f.s, func(tx pgx.Tx) (*combat.Change, error) {
						return db.NewCombatRepository(f.s.pool).StartInTx(f.ctx, tx, f.actor, combat.StartInput{CharacterID: characterID, LocationID: f.landing, NPCSpawnID: spawn, Key: "queued-invasion-start"}, combat.NPCStats{HP: 200})
					})
				}
				done <- e
			}()
			awaitResetUserLock(t, f.ctx, f.s, pid, done)
			if _, err = blocker.Exec(f.ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM planet_invasions WHERE id=$1`, f.invasion); err != nil {
				t.Fatal(err)
			}
			if err = blocker.Commit(f.ctx); err != nil {
				t.Fatal(err)
			}
			err = <-done
			if operation == "move" {
				if err != nil || moved == nil || !moved.ReturnedHome || moved.Position.Planet.Code != "coruscant" {
					t.Fatalf("expired queued movement: %+v %v", moved, err)
				}
			} else {
				want := world.ErrAccessDenied
				if operation == "defender_combat" {
					want = combat.ErrNPCUnavailable
				}
				if !errors.Is(err, want) {
					t.Fatalf("expired queued %s: %v", operation, err)
				}
			}
		})
	}
}
