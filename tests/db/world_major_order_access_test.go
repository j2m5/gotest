package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/world"
)

func insertAccessOrder(t *testing.T, ctx context.Context, s *testStorage, code string, planet, location int, start, end string) int {
	t.Helper()
	var id int
	err := s.pool.QueryRow(ctx, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
 SELECT $1,'Test order',faction_id,$2,$3,12,clock_timestamp()+$4::interval,clock_timestamp()+$5::interval FROM characters WHERE id=1 RETURNING id`, code, planet, location, start, end).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestMajorOrderGrantsWholePlanetThenExpires(t *testing.T) {
	s, ctx, service, actor, start := travelFixture(t)
	planet := planetID(t, ctx, s, "manaan")
	var landing, other int
	if err := s.pool.QueryRow(ctx, `SELECT min(id),max(id) FROM locations WHERE planet_id=$1`, planet).Scan(&landing, &other); err != nil {
		t.Fatal(err)
	}
	order := insertAccessOrder(t, ctx, s, "test_manaan", planet, landing, "-1 hour", "2 seconds")
	nav, err := service.Navigation(ctx, actor, 1)
	if err != nil || nav.MajorOrder == nil || nav.MajorOrder.Code != "test_manaan" || nav.MajorOrder.Status != "active" || nav.MajorOrder.Victories != 0 {
		t.Fatalf("order navigation: %+v %v", nav, err)
	}
	for _, d := range nav.Destinations {
		if d.PlanetID == planet && (!d.CanTravel || d.Reason != "major_order") {
			t.Fatalf("order destination: %+v", d)
		}
	}
	moved, err := service.Travel(ctx, actor, world.TravelInput{CharacterID: 1, PlanetID: planet, FromLocationID: start})
	if err != nil {
		t.Fatal(err)
	}
	locations, err := service.Locations(ctx, actor, 1, planet)
	if err != nil || locations.ReturnRequired || len(locations.Locations) < 2 {
		t.Fatalf("locations: %+v %v", locations, err)
	}
	moved, err = service.Move(ctx, actor, world.MoveInput{CharacterID: 1, LocationID: other, FromLocationID: moved.Position.Location.ID})
	if err != nil || moved.ReturnedHome || moved.Position.Location.ID != other {
		t.Fatalf("whole planet movement: %+v %v", moved, err)
	}
	if _, err = db.NewNPCRepository(s.pool).List(ctx, actor, 1, other); err != nil {
		t.Fatalf("order NPCs: %v", err)
	}
	var spawn int
	if err = s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, other).Scan(&spawn); err != nil {
		t.Fatal(err)
	}
	in := combat.StartInput{CharacterID: 1, LocationID: other, NPCSpawnID: spawn, Key: "order-active"}
	battle := startBattle(t, ctx, s, actor, in)
	mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE id=$1`, order)
	// Existing battles retain replay access after expiry; no new encounter starts.
	replayed := startBattle(t, ctx, s, actor, in)
	if !replayed.Replayed || replayed.Battle.ID != battle.Battle.ID {
		t.Fatal("expired order prevented battle replay")
	}
	mustExec(t, ctx, s, `UPDATE battles SET status='retreated',ended_at=clock_timestamp() WHERE id=$1`, battle.Battle.ID)
	in.Key = "order-expired"
	_, err = combatTransaction(ctx, s, func(tx pgx.Tx) (*combat.Change, error) {
		return db.NewCombatRepository(s.pool).StartInTx(ctx, tx, actor, in, combat.NPCStats{HP: 200})
	})
	if !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("expired combat access: %v", err)
	}
	if _, err = db.NewNPCRepository(s.pool).List(ctx, actor, 1, other); !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("expired NPC access: %v", err)
	}
	nav, err = service.Navigation(ctx, actor, 1)
	if err != nil || nav.MajorOrder == nil || nav.MajorOrder.Status != "expired" || !nav.ReturnRequired {
		t.Fatalf("expired navigation: %+v %v", nav, err)
	}
	locations, err = service.Locations(ctx, actor, 1, planet)
	if err != nil || !locations.ReturnRequired {
		t.Fatalf("expired locations: %+v %v", locations, err)
	}
	returned, err := service.Move(ctx, actor, world.MoveInput{CharacterID: 1, LocationID: landing, FromLocationID: other})
	if err != nil || !returned.ReturnedHome || returned.Position.Planet.Code != "dromund_kaas" {
		t.Fatalf("expiry reconciliation: %+v %v", returned, err)
	}
}

func TestMajorOrderNavigationUsesLatestStartedEvenAfterOutcome(t *testing.T) {
	s, ctx, service, actor, _ := travelFixture(t)
	planet := planetID(t, ctx, s, "manaan")
	var location int
	if err := s.pool.QueryRow(ctx, `SELECT min(id) FROM locations WHERE planet_id=$1`, planet).Scan(&location); err != nil {
		t.Fatal(err)
	}
	insertAccessOrder(t, ctx, s, "older_active", planet, location, "-3 hours", "1 hour")
	insertAccessOrder(t, ctx, s, "latest_expired", planet, location, "-2 hours", "-1 hour")
	mustExec(t, ctx, s, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
 SELECT 'tie_expired',title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at FROM major_orders WHERE code='latest_expired'`)
	insertAccessOrder(t, ctx, s, "future", planet, location, "1 hour", "2 hours")
	nav, err := service.Navigation(ctx, actor, 1)
	if err != nil || nav.MajorOrder == nil || nav.MajorOrder.Code != "tie_expired" || nav.MajorOrder.Status != "expired" {
		t.Fatalf("latest started: %+v %v", nav, err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	nav, err = service.Navigation(ctx, actor, 2)
	if err != nil || nav.MajorOrder != nil {
		t.Fatalf("other faction saw order: %+v %v", nav, err)
	}
	if _, err = service.Travel(ctx, actor, world.TravelInput{CharacterID: 2, PlanetID: planet, FromLocationID: nav.Position.Location.ID}); !errors.Is(err, world.ErrAccessDenied) {
		t.Fatalf("foreign faction order access: %v", err)
	}
}

// A check before acquiring the target/spawn lock would admit these operations
// after expiry. Each case waits on a real database lock across its deadline.
func TestMajorOrderExpiryWhileWaiting(t *testing.T) {
	for _, operation := range []string{"travel", "move", "combat"} {
		t.Run(operation, func(t *testing.T) {
			s, ctx, service, actor, start := travelFixture(t)
			planet := planetID(t, ctx, s, "manaan")
			var first, last int
			if err := s.pool.QueryRow(ctx, `SELECT min(id),max(id) FROM locations WHERE planet_id=$1`, planet).Scan(&first, &last); err != nil {
				t.Fatal(err)
			}
			if err := s.pool.QueryRow(ctx, `SELECT id FROM locations WHERE planet_id=$1 ORDER BY recommended_level,position,id LIMIT 1`, planet).Scan(&first); err != nil {
				t.Fatal(err)
			}
			if operation != "travel" {
				mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=1`, first)
				start = first
			}
			order := insertAccessOrder(t, ctx, s, "wait_order", planet, first, "-1 hour", "2 seconds")
			blocker, err := s.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer blocker.Rollback(ctx)
			var pid, spawn int
			query := `SELECT pg_backend_pid() FROM locations WHERE id=$1 FOR UPDATE`
			locked := first
			if operation == "move" {
				locked = last
			}
			if operation == "combat" {
				if err = s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, first).Scan(&spawn); err != nil {
					t.Fatal(err)
				}
				query = `SELECT pg_backend_pid() FROM npc_spawns WHERE id=$1 FOR UPDATE`
				locked = spawn
			}
			if err = blocker.QueryRow(ctx, query, locked).Scan(&pid); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			var moved *world.TravelResult
			go func() {
				var e error
				switch operation {
				case "travel":
					moved, e = service.Travel(ctx, actor, world.TravelInput{CharacterID: 1, PlanetID: planet, FromLocationID: start})
				case "move":
					moved, e = service.Move(ctx, actor, world.MoveInput{CharacterID: 1, LocationID: last, FromLocationID: start})
				case "combat":
					_, e = combatTransaction(ctx, s, func(tx pgx.Tx) (*combat.Change, error) {
						return db.NewCombatRepository(s.pool).StartInTx(ctx, tx, actor, combat.StartInput{CharacterID: 1, LocationID: first, NPCSpawnID: spawn, Key: "waiting_start"}, combat.NPCStats{HP: 200})
					})
				}
				done <- e
			}()
			awaitResetUserLock(t, ctx, s, pid, done)
			if _, err = blocker.Exec(ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE id=$1`, order); err != nil {
				t.Fatal(err)
			}
			if err = blocker.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			err = <-done
			if operation == "move" {
				if err != nil || moved == nil || !moved.ReturnedHome || moved.Position.Planet.Code != "dromund_kaas" {
					t.Fatalf("expired queued movement: %+v %v", moved, err)
				}
			} else if !errors.Is(err, world.ErrAccessDenied) {
				t.Fatalf("expired queued %s: %v", operation, err)
			}
		})
	}
}
