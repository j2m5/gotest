package db_test

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gotest/internal/seed"
	"reflect"
	"testing"
	"time"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/world"
)

const placementAttackMigration = "20261122000100_location_npc_attack_steps"
const capitalElitePatternSeed = "61_capital_elite_50.sql"

type placementPatternRoute struct {
	characterID                  int
	planet, area, code, template string
}

var capitalElitePatternRoutes = []placementPatternRoute{
	{2, "coruscant", "deep_underlevels", "elite", "ancient_automaton"},
	{1, "dromund_kaas", "sealed_sanctum", "elite", "guardian_droid"},
}

type placementPatternEncounter struct {
	s           *testStorage
	ctx         context.Context
	actor       character.Actor
	in          combat.StartInput
	placementID int
	repository  *db.CombatRepository
}

func newPlacementPatternEncounter(t *testing.T, s *testStorage, ctx context.Context, route placementPatternRoute) placementPatternEncounter {
	t.Helper()
	f := placementPatternEncounter{s: s, ctx: ctx, actor: repositoryActor(t, ctx, s, 1, "placement-pattern"), repository: seededCombatRepository(s.pool, ordinaryCombatSeed)}
	f.in.CharacterID = route.characterID
	c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, f.actor, &f.in.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	err = s.pool.QueryRow(ctx, `SELECT l.id,n.id,sp.id FROM location_npcs n
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN npc_templates nt ON nt.id=n.npc_template_id JOIN npc_spawns sp ON sp.location_npc_id=n.id
 WHERE p.code=$1 AND l.code=$2 AND n.code=$3 AND nt.code=$4 AND sp.slot=1`, route.planet, route.area, route.code, route.template).Scan(&f.in.LocationID, &f.placementID, &f.in.NPCSpawnID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.NewWorldRepository(s.pool).Move(ctx, f.actor, world.MoveInput{CharacterID: c.ID, FromLocationID: c.LocationID, LocationID: f.in.LocationID})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f placementPatternEncounter) start(t *testing.T, key string) *combat.Result {
	t.Helper()
	in := f.in
	in.Key = key
	result, err := f.repository.Start(f.ctx, f.actor, in)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func (f placementPatternEncounter) rules(t *testing.T, battleID int64) combat.Rules {
	t.Helper()
	var raw []byte
	if err := f.s.pool.QueryRow(f.ctx, `SELECT rules FROM battle_executions WHERE battle_id=$1`, battleID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var rules combat.Rules
	if err := json.Unmarshal(raw, &rules); err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestPlacementAttackPatternOrdersGappedStepsAtStart(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "60_capital_trophy_helmets_45.sql")
	f := newPlacementPatternEncounter(t, s, ctx, capitalElitePatternRoutes[0])
	// Insertion order differs from attack order; positions need not be contiguous.
	mustExec(t, ctx, s, `INSERT INTO location_npc_attack_steps(location_npc_id,position,attack_code,delay_ms)
 VALUES($1,9,'npc_heavy_strike',7000),($1,2,'npc_strike',5000)`, f.placementID)
	started := f.start(t, "ordered-steps")
	rules := f.rules(t, started.Battle.ID)
	ordinary, _ := combat.RulesFor(50, "elite")
	normal, heavy := ordinary.Pattern[1], ordinary.Pattern[0]
	normal.DelayMS, heavy.DelayMS = 5000, 7000
	want := ordinary
	want.Pattern = []combat.Step{normal, heavy}
	if !reflect.DeepEqual(rules, want) {
		t.Fatalf("placement pattern snapshot: got %+v; want %+v", rules, want)
	}
	view, err := f.repository.View(ctx, f.actor, started.Battle.ID, f.in.CharacterID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if view.NextActionAt == nil || !view.NextActionAt.Equal(started.Battle.CreatedAt.Add(5*time.Second)) {
		t.Fatalf("first deadline: got %v; created %v, want +5s", view.NextActionAt, started.Battle.CreatedAt)
	}
}

func assertPlacementRules(t *testing.T, f placementPatternEncounter, result *combat.Result, want combat.Rules) {
	t.Helper()
	if got := f.rules(t, result.Battle.ID); !reflect.DeepEqual(got, want) {
		t.Fatalf("rules: got %+v; want %+v", got, want)
	}
	if result.Battle.NPC.HP != want.HP || result.Battle.NPC.HPCurrent != want.HP {
		t.Fatalf("new full NPC health: %+v, want %d", result.Battle.NPC, want.HP)
	}
	var next time.Time
	if err := f.s.pool.QueryRow(f.ctx, `SELECT next_action_at FROM battle_executions WHERE battle_id=$1`, result.Battle.ID).Scan(&next); err != nil {
		t.Fatal(err)
	}
	wantAt := result.Battle.CreatedAt.Add(time.Duration(want.Pattern[0].DelayMS) * time.Millisecond)
	if !next.Equal(wantAt) {
		t.Fatalf("first action deadline: got %v, want %v", next, wantAt)
	}
}

func capitalEliteRules(t *testing.T) combat.Rules {
	t.Helper()
	rules, err := combat.RulesFor(50, "elite")
	if err != nil {
		t.Fatal(err)
	}
	normal, heavy := rules.Pattern[1], rules.Pattern[0]
	second := normal
	normal.DelayMS, second.DelayMS, heavy.DelayMS = 5000, 8000, 3000
	rules.HP = 725
	rules.Pattern = []combat.Step{normal, second, heavy}
	return rules
}

func TestCapitalElitePatternSeedPreservesActiveBattle(t *testing.T) {
	for _, route := range capitalElitePatternRoutes {
		t.Run(route.planet, func(t *testing.T) {
			s, ctx := characterTestStorageThroughSeed(t, "", "60_capital_trophy_helmets_45.sql")
			f := newPlacementPatternEncounter(t, s, ctx, route)
			before := f.start(t, "before-elite-seed")
			oldRules, err := combat.RulesFor(50, "elite")
			if err != nil {
				t.Fatal(err)
			}
			assertPlacementRules(t, f, before, oldRules)
			if _, err := seed.Run(ctx, s.pool, testSeedDirectory(t, "", capitalElitePatternSeed)); err != nil {
				t.Fatal(err)
			}
			replay := f.start(t, "before-elite-seed")
			if !replay.Replayed || replay.Battle.ID != before.Battle.ID {
				t.Fatalf("old start replay: %+v", replay)
			}
			assertPlacementRules(t, f, replay, oldRules)
			retired, err := f.repository.Retreat(ctx, f.actor, before.Battle.ID, f.in.CharacterID)
			if err != nil || retired.Battle.NPC.HPCurrent != 1944 {
				t.Fatalf("old snapshot on retreat: %+v, %v", retired, err)
			}
			fresh := f.start(t, "after-elite-seed")
			if fresh.Replayed {
				t.Fatal("new command replayed previous battle")
			}
			assertPlacementRules(t, f, fresh, capitalEliteRules(t))
		})
	}
}

func TestCapitalElitePatternDeadlinesFollowSeededSteps(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", capitalElitePatternSeed)
	f := newPlacementPatternEncounter(t, s, ctx, capitalElitePatternRoutes[1])
	// This checks scheduling, not survival: enough health to observe a complete cycle.
	mustExec(t, ctx, s, `UPDATE characters SET hp=10000,hp_current=10000 WHERE id=$1`, f.in.CharacterID)
	started := f.start(t, "seeded-deadlines")
	assertPlacementRules(t, f, started, capitalEliteRules(t))
	for i, step := range []struct {
		code      string
		nextDelay time.Duration
	}{
		{"npc_strike", 8 * time.Second}, {"npc_strike", 3 * time.Second}, {"npc_heavy_strike", 5 * time.Second},
	} {
		var due time.Time
		if err := s.pool.QueryRow(ctx, `UPDATE battle_executions SET next_action_at=clock_timestamp() WHERE battle_id=$1 RETURNING next_action_at`, started.Battle.ID).Scan(&due); err != nil {
			t.Fatal(err)
		}
		if _, err := f.repository.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
		var next time.Time
		var code string
		if err := s.pool.QueryRow(ctx, `SELECT next_action_at FROM battle_executions WHERE battle_id=$1`, started.Battle.ID).Scan(&next); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, `SELECT payload->>'ability_code' FROM battle_events WHERE battle_id=$1 AND payload->>'actor'='npc' ORDER BY sequence DESC LIMIT 1`, started.Battle.ID).Scan(&code); err != nil {
			t.Fatal(err)
		}
		if code != step.code || !next.Equal(due.Add(step.nextDelay)) {
			t.Fatalf("step %d: code=%s, next=%v; want %s then %v", i+1, code, next, step.code, due.Add(step.nextDelay))
		}
	}
}

func TestCapitalElitePatternLeavesOtherPlacementsUnchanged(t *testing.T) {
	for _, route := range []placementPatternRoute{
		{2, "coruscant", "sealed_sectors", "elite", "ancient_automaton"},
		{1, "dromund_kaas", "sealed_sanctum", "normal", "guardian_droid"},
	} {
		t.Run(route.area+"/"+route.code, func(t *testing.T) {
			s, ctx := characterTestStorageThroughSeed(t, "", capitalElitePatternSeed)
			f := newPlacementPatternEncounter(t, s, ctx, route)
			started := f.start(t, "unchanged-placement")
			want, err := combat.RulesFor(started.Battle.NPC.Level, route.code)
			if err != nil {
				t.Fatal(err)
			}
			// Seed57 already customizes this normal placement XP; pattern/HP stay standard.
			if route.code == "normal" {
				want.Experience = 4500
			}
			assertPlacementRules(t, f, started, want)
		})
	}
}

type storedPlacementStep struct {
	position int
	code     string
	delay    int
}

func placementSteps(t *testing.T, ctx context.Context, s *testStorage, id int) []storedPlacementStep {
	t.Helper()
	rows, err := s.pool.Query(ctx, `SELECT position,attack_code,delay_ms FROM location_npc_attack_steps WHERE location_npc_id=$1 ORDER BY position`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []storedPlacementStep
	for rows.Next() {
		var step storedPlacementStep
		if err := rows.Scan(&step.position, &step.code, &step.delay); err != nil {
			t.Fatal(err)
		}
		out = append(out, step)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCapitalElitePatternReseedKeepsEditedAndRemovedSteps(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "60_capital_trophy_helmets_45.sql")
	f := newPlacementPatternEncounter(t, s, ctx, capitalElitePatternRoutes[0])
	// Same template and rank in the target area, but a different stable placement code.
	mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT location_id,npc_template_id,'extra_elite',4,50,'elite' FROM location_npcs WHERE id=$1`, f.placementID)
	catalog := testSeedDirectory(t, "", capitalElitePatternSeed)
	if _, err := seed.Run(ctx, s.pool, catalog); err != nil {
		t.Fatal(err)
	}
	var steps, placements, health int
	if err := s.pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT location_npc_id) FROM location_npc_attack_steps`).Scan(&steps, &placements); err != nil || steps != 6 || placements != 2 {
		t.Fatalf("seeded attack scope: %d steps/%d placements, %v", steps, placements, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM location_npc_health`).Scan(&health); err != nil || health != 20 {
		t.Fatalf("health overrides through61: got %d, want 20, %v", health, err)
	}
	mustExec(t, ctx, s, `UPDATE location_npc_health SET max_hp=777 WHERE location_npc_id=$1`, f.placementID)
	mustExec(t, ctx, s, `UPDATE location_npc_attack_steps SET delay_ms=6000 WHERE location_npc_id=$1 AND position=1`, f.placementID)
	mustExec(t, ctx, s, `DELETE FROM location_npc_attack_steps WHERE location_npc_id=$1 AND position>=2`, f.placementID)
	// Even one remaining step marks this placement as deliberately configured.
	want := []storedPlacementStep{{1, "npc_strike", 6000}}
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, catalog); err != nil {
			t.Fatal(err)
		}
		if got := placementSteps(t, ctx, s, f.placementID); !reflect.DeepEqual(got, want) {
			t.Fatalf("reseed repaired an intentionally edited pattern: %+v, want %+v", got, want)
		}
		var hp int
		if err := s.pool.QueryRow(ctx, `SELECT max_hp FROM location_npc_health WHERE location_npc_id=$1`, f.placementID).Scan(&hp); err != nil || hp != 777 {
			t.Fatalf("custom HP not preserved: %d, %v", hp, err)
		}
	}
	fresh := f.start(t, "custom-seeded-pattern")
	rules := capitalEliteRules(t)
	rules.HP = 777
	rules.Pattern = []combat.Step{rules.Pattern[0]}
	rules.Pattern[0].DelayMS = 6000
	assertPlacementRules(t, f, fresh, rules)
}

func TestPlacementAttackMigrationRoundTripAndConstraints(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, placementAttackMigration)
	var healthBefore, healthAfter int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM location_npc_health`).Scan(&healthBefore); err != nil {
		t.Fatal(err)
	}
	executeMigration(t, ctx, s, placementAttackMigration+".up.sql")
	executeMigration(t, ctx, s, placementAttackMigration+".down.sql")
	var table *string
	if err := s.pool.QueryRow(ctx, `SELECT to_regclass('location_npc_attack_steps')::text`).Scan(&table); err != nil || table != nil {
		t.Fatalf("down left attack table: %v, %v", table, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM location_npc_health`).Scan(&healthAfter); err != nil || healthAfter != healthBefore {
		t.Fatalf("down changed existing health: got %d, want %d, %v", healthAfter, healthBefore, err)
	}
	executeMigration(t, ctx, s, placementAttackMigration+".up.sql")
	var id int
	if err := s.pool.QueryRow(ctx, `SELECT id FROM location_npcs WHERE code='elite' ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO location_npc_attack_steps(location_npc_id,position,attack_code,delay_ms)
 VALUES($1,1,'npc_strike',1000),($1,16,'npc_heavy_strike',60000)`, id)
	for _, tc := range []struct {
		name     string
		position int
		code     any
		delay    any
		state    string
	}{
		{"position below minimum", 0, "npc_strike", 1000, "23514"},
		{"position above maximum", 17, "npc_strike", 1000, "23514"},
		{"unsupported attack", 2, "player_attack", 1000, "23514"},
		{"missing attack", 2, nil, 1000, "23502"},
		{"missing delay", 2, "npc_strike", nil, "23502"},
		{"delay below minimum", 2, "npc_strike", 999, "23514"},
		{"delay above maximum", 2, "npc_strike", 60001, "23514"},
		{"duplicate position", 1, "npc_heavy_strike", 2000, "23505"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.pool.Exec(ctx, `INSERT INTO location_npc_attack_steps(location_npc_id,position,attack_code,delay_ms) VALUES($1,$2,$3,$4)`, id, tc.position, tc.code, tc.delay)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != tc.state {
				t.Fatalf("want SQLSTATE %s, got %v", tc.state, err)
			}
		})
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO location_npc_attack_steps(location_npc_id,position,attack_code,delay_ms) SELECT max(id)+1000,1,'npc_strike',1000 FROM location_npcs`)
	wantForeignKey(t, err)
}
