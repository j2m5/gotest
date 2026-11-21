package db_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/seed"
	"gotest/internal/world"
)

const npcHealthMigration = "20261119000200_location_npc_health"

func TestServiceWalkwaysMarauderBattleHealth(t *testing.T) {
	checkStrongPlacementHealth(t, 2, "coruscant", "service_walkways", "underworld_scavenger")
}

func TestJungleRoadTombRaiderBattleHealth(t *testing.T) {
	checkStrongPlacementHealth(t, 1, "dromund_kaas", "jungle_road", "tomb_raider")
}

func checkStrongPlacementHealth(t *testing.T, characterID int, planet, location, template string) {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "placement-health")
	c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &characterID)
	if err != nil {
		t.Fatal(err)
	}
	in := combat.StartInput{CharacterID: characterID}
	var placementID int
	if err := s.pool.QueryRow(ctx, `SELECT l.id,n.id,s.id FROM planets p
 JOIN locations l ON l.planet_id=p.id JOIN location_npcs n ON n.location_id=l.id
 JOIN npc_templates t ON t.id=n.npc_template_id JOIN npc_spawns s ON s.location_npc_id=n.id
 WHERE p.code=$1 AND l.code=$2 AND n.code='strong' AND t.code=$3 AND s.slot=1`, planet, location, template).
		Scan(&in.LocationID, &placementID, &in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewWorldRepository(s.pool).Move(ctx, actor, world.MoveInput{
		CharacterID: characterID, FromLocationID: c.LocationID, LocationID: in.LocationID,
	}); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id
 WHERE c.id=$1 ON CONFLICT DO NOTHING`, in.CharacterID)
	r := seededCombatRepository(s.pool, ordinaryCombatSeed)
	start := func(key string, wantHP int) *combat.Battle {
		t.Helper()
		in.Key = key
		result, err := r.Start(ctx, actor, in)
		if err != nil {
			t.Fatal(err)
		}
		b := result.Battle
		if result.Replayed || b.NPC.Level != 8 || b.NPC.Rank != "strong" || b.NPC.HP != wantHP || b.NPC.HPCurrent != wantHP {
			t.Fatalf("new encounter: %+v, want %d full HP", b, wantHP)
		}
		view, err := r.View(ctx, actor, b.ID, in.CharacterID, 0)
		if err != nil || len(view.Events) != 1 || view.Events[0].Kind != "started" || view.Events[0].NPCHP != wantHP {
			t.Fatalf("initial event for %d HP: %+v, %v", wantHP, view, err)
		}
		return b
	}
	first := start("npc:first", 224)
	want, err := combat.RulesFor(8, "strong")
	if err != nil {
		t.Fatal(err)
	}
	want.HP = 224
	var rules combat.Rules
	var encoded []byte
	if err := s.pool.QueryRow(ctx, `SELECT rules FROM battle_executions WHERE battle_id=$1`, first.ID).Scan(&encoded); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &rules); err != nil || !reflect.DeepEqual(rules, want) {
		t.Fatalf("encounter rules: %+v, want %+v, %v", rules, want, err)
	}
	ability := basicAbilityID(t, ctx, s, in.CharacterID)
	hit, err := r.Use(ctx, actor, first.ID, combat.UseInput{CharacterID: in.CharacterID, AbilityID: ability, Key: "npc:hit"})
	if err != nil || hit.Battle.NPC.HPCurrent >= 224 || hit.Battle.NPC.HPCurrent <= 0 {
		t.Fatalf("damage: %+v, %v", hit, err)
	}
	retreat, err := r.Retreat(ctx, actor, first.ID, in.CharacterID)
	if err != nil || retreat.Battle.Status != combat.Retreated || retreat.Battle.NPC.HPCurrent != 224 {
		t.Fatalf("restore on retreat: %+v, %v", retreat, err)
	}
	second := start("npc:second", 224)
	mustExec(t, ctx, s, `UPDATE location_npc_health SET max_hp=237 WHERE location_npc_id=$1`, placementID)
	replay, err := r.Start(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.Battle.ID != second.ID || replay.Battle.NPC.HP != 224 {
		t.Fatalf("active encounter after rebalance: %+v, %v", replay, err)
	}
	retreat, err = r.Retreat(ctx, actor, second.ID, in.CharacterID)
	if err != nil || retreat.Battle.NPC.HPCurrent != 224 {
		t.Fatalf("active encounter snapshot: %+v, %v", retreat, err)
	}
	start("npc:rebalanced", 237)
}

func TestUnconfiguredNPCsKeepRankHealth(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	r := seededCombatRepository(s.pool, ordinaryCombatSeed)
	for _, other := range []struct {
		planet, location, rank, template string
		characterID, wantHP              int
	}{
		{"coruscant", "freight_docks", "normal", "underworld_scavenger", 2, 180},
		{"tython", "misty_slopes", "strong", "tython_flesh_raider_hunter", 2, 288},
		{"dromund_kaas", "forgotten_ruins", "normal", "tomb_raider", 1, 360},
	} {
		if err := s.pool.QueryRow(ctx, `SELECT l.id,s.id FROM planets p JOIN locations l ON l.planet_id=p.id
 JOIN location_npcs n ON n.location_id=l.id JOIN npc_templates t ON t.id=n.npc_template_id
 JOIN npc_spawns s ON s.location_npc_id=n.id
 WHERE p.code=$1 AND l.code=$2 AND n.rank=$3 AND t.code=$4 AND s.slot=1`,
			other.planet, other.location, other.rank, other.template).Scan(&in.LocationID, &in.NPCSpawnID); err != nil {
			t.Fatal(err)
		}
		in.CharacterID = other.characterID
		if _, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &in.CharacterID); err != nil {
			t.Fatal(err)
		}
		mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=$2`, in.LocationID, in.CharacterID)
		in.Key = other.location
		start, err := r.Start(ctx, actor, in)
		if err != nil || start.Battle.NPC.HP != other.wantHP || start.Battle.NPC.HPCurrent != other.wantHP {
			t.Fatalf("%s: %+v, want %d HP, %v", other.location, start, other.wantHP, err)
		}
		if _, err := r.Retreat(ctx, actor, start.Battle.ID, in.CharacterID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocationNPCHealthMigrationAndReseed(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, npcHealthMigration)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, npcHealthMigration+"."+direction+".sql")
	}
	seeds := filepath.Join("..", "..", "seeds")
	if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
		t.Fatal(err)
	}
	var total, matching int
	const counts = `SELECT count(*),count(*) FILTER (WHERE max_hp=$1) FROM location_npc_health`
	if err := s.pool.QueryRow(ctx, counts, 224).Scan(&total, &matching); err != nil || total != 2 || matching != 2 {
		t.Fatalf("seeded health overrides: %d/%d at 224 HP, %v", matching, total, err)
	}
	_, err := s.pool.Exec(ctx, `UPDATE location_npc_health SET max_hp=0`)
	requireConstraint(t, err, "23514", "location_npc_health_max_hp_check")
	mustExec(t, ctx, s, `UPDATE location_npc_health SET max_hp=237`)
	if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, counts, 237).Scan(&total, &matching); err != nil || total != 2 || matching != 2 {
		t.Fatalf("reseeded health overrides: %d/%d preserved, %v", matching, total, err)
	}
}
