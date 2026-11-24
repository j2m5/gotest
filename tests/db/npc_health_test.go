package db_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/seed"
	"gotest/internal/world"
)

const npcHealthMigration = "20261119000200_location_npc_health"

func TestServiceWalkwaysMarauderBattleHealth(t *testing.T) {
	checkStrongPlacementHealth(t, 2, "coruscant", "service_walkways", "underworld_scavenger", 8, 224)
}

func TestJungleRoadTombRaiderBattleHealth(t *testing.T) {
	checkStrongPlacementHealth(t, 1, "dromund_kaas", "jungle_road", "tomb_raider", 8, 224)
}

func TestCapitalStrongEncounterHealth(t *testing.T) {
	t.Run("Coruscant", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "workshop_quarter", "gang_enforcer", 18, 350)
	})
	t.Run("Dromund Kaas", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "quarry_trails", "imperial_deserter", 18, 350)
	})
	t.Run("Lower Markets", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "lower_markets", "hired_sharpshooter", 23, 510)
	})
	t.Run("Storm Marshes", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "storm_marshes", "jungle_predator", 23, 510)
	})
	t.Run("Abandoned Factories", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "abandoned_factories", "rogue_sentry", 28, 515)
	})
	t.Run("Forgotten Ruins", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "forgotten_ruins", "guardian_droid", 28, 515)
	})
	t.Run("Transit Tunnels", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "transit_tunnels", "hired_sharpshooter", 33, 545)
	})
	t.Run("Shadow Gorges", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "shadow_gorges", "imperial_deserter", 33, 545)
	})
	t.Run("Power Sublevels", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "power_sublevels", "gang_enforcer", 38, 550)
	})
	t.Run("Ancient Catacombs", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "ancient_catacombs", "guardian_droid", 38, 550)
	})
	t.Run("Sealed Sectors", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "sealed_sectors", "rogue_sentry", 43, 551)
	})
	t.Run("Ritual Grounds", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "ritual_grounds", "guardian_droid", 43, 551)
	})
	t.Run("Deep Underlevels", func(t *testing.T) {
		checkStrongPlacementHealth(t, 2, "coruscant", "deep_underlevels", "gang_leader", 48, 553)
	})
	t.Run("Sealed Sanctum", func(t *testing.T) {
		checkStrongPlacementHealth(t, 1, "dromund_kaas", "sealed_sanctum", "secret_cultist", 48, 553)
	})
}

func checkStrongPlacementHealth(t *testing.T, characterID int, planet, location, template string, level, fullHP int) {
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
		if result.Replayed || b.NPC.Level != level || b.NPC.Rank != "strong" || b.NPC.HP != wantHP || b.NPC.HPCurrent != wantHP {
			t.Fatalf("new encounter: %+v, want %d full HP", b, wantHP)
		}
		view, err := r.View(ctx, actor, b.ID, in.CharacterID, 0)
		if err != nil || len(view.Events) != 1 || view.Events[0].Kind != "started" || view.Events[0].NPCHP != wantHP {
			t.Fatalf("initial event for %d HP: %+v, %v", wantHP, view, err)
		}
		return b
	}
	first := start("npc:first", fullHP)
	want, err := combat.RulesFor(level, "strong")
	if err != nil {
		t.Fatal(err)
	}
	want.HP = fullHP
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
	if err != nil || hit.Battle.NPC.HPCurrent >= fullHP || hit.Battle.NPC.HPCurrent <= 0 {
		t.Fatalf("damage: %+v, %v", hit, err)
	}
	retreat, err := r.Retreat(ctx, actor, first.ID, in.CharacterID)
	if err != nil || retreat.Battle.Status != combat.Retreated || retreat.Battle.NPC.HPCurrent != fullHP {
		t.Fatalf("restore on retreat: %+v, %v", retreat, err)
	}
	second := start("npc:second", fullHP)
	newHP := fullHP + 13
	mustExec(t, ctx, s, `UPDATE location_npc_health SET max_hp=$1 WHERE location_npc_id=$2`, newHP, placementID)
	replay, err := r.Start(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.Battle.ID != second.ID || replay.Battle.NPC.HP != fullHP {
		t.Fatalf("active encounter after rebalance: %+v, %v", replay, err)
	}
	retreat, err = r.Retreat(ctx, actor, second.ID, in.CharacterID)
	if err != nil || retreat.Battle.NPC.HPCurrent != fullHP {
		t.Fatalf("active encounter snapshot: %+v, %v", retreat, err)
	}
	start("npc:rebalanced", newHP)
}

type capitalHealthUpdate struct {
	previousSeed, healthSeed         string
	republicLocation, empireLocation string
	level, oldHP, newHP              int
}

func TestCapitalStrongHealthReseedScopeAndActiveBattle(t *testing.T) {
	for _, update := range []capitalHealthUpdate{
		{previousSeed: "33_swift_weapons.sql", healthSeed: "34_capital_strong_health.sql",
			republicLocation: "workshop_quarter", empireLocation: "quarry_trails", level: 18, oldHP: 528, newHP: 350},
		{previousSeed: "38_capital_trophy_weapons.sql", healthSeed: "39_capital_strong_23_health.sql",
			republicLocation: "lower_markets", empireLocation: "storm_marshes", level: 23, oldHP: 648, newHP: 510},
		{previousSeed: "42_capital_trophy_leggings.sql", healthSeed: "43_capital_strong_28_health.sql",
			republicLocation: "abandoned_factories", empireLocation: "forgotten_ruins", level: 28, oldHP: 768, newHP: 515},
		{previousSeed: "46_capital_trophy_weapons_30.sql", healthSeed: "47_capital_strong_33_health.sql",
			republicLocation: "transit_tunnels", empireLocation: "shadow_gorges", level: 33, oldHP: 888, newHP: 545},
		{previousSeed: "50_capital_trophy_boots_35.sql", healthSeed: "51_capital_strong_38_health.sql",
			republicLocation: "power_sublevels", empireLocation: "ancient_catacombs", level: 38, oldHP: 1008, newHP: 550},
		{previousSeed: "54_capital_trophy_bracers_40.sql", healthSeed: "55_capital_strong_43_health.sql",
			republicLocation: "sealed_sectors", empireLocation: "ritual_grounds", level: 43, oldHP: 1128, newHP: 551},
		{previousSeed: "58_capital_trophy_leggings_45.sql", healthSeed: "59_capital_strong_48_health.sql",
			republicLocation: "deep_underlevels", empireLocation: "sealed_sanctum", level: 48, oldHP: 1248, newHP: 553},
	} {
		t.Run(update.empireLocation, func(t *testing.T) {
			checkCapitalHealthUpdate(t, update)
		})
	}
}

func checkCapitalHealthUpdate(t *testing.T, update capitalHealthUpdate) {
	t.Helper()
	s, ctx := characterTestStorageThroughSeed(t, "", update.previousSeed)
	updatedCatalog := testSeedDirectory(t, "", update.healthSeed)
	mustExec(t, ctx, s, `INSERT INTO location_npc_health(location_npc_id,max_hp)
 SELECT n.id,$2 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='coruscant' AND l.code=$1 AND n.code='strong'`, update.republicLocation, update.newHP+21)
	mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT n.location_id,n.npc_template_id,'extra_strong',4,$2,'strong'
 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='dromund_kaas' AND l.code=$1 AND n.code='strong'`, update.empireLocation, update.level)
	actor := repositoryActor(t, ctx, s, 1, "strong-reseed")
	in := combat.StartInput{CharacterID: 1, Key: "strong:original"}
	c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &in.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	var placementID int
	if err := s.pool.QueryRow(ctx, `SELECT l.id,n.id,sp.id FROM location_npcs n JOIN npc_spawns sp ON sp.location_npc_id=n.id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='dromund_kaas' AND l.code=$1 AND n.code='strong' AND sp.slot=1`, update.empireLocation).
		Scan(&in.LocationID, &placementID, &in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewWorldRepository(s.pool).Move(ctx, actor, world.MoveInput{CharacterID: c.ID, FromLocationID: c.LocationID, LocationID: in.LocationID}); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT $1,ability_id FROM class_abilities WHERE class_id=$2 ON CONFLICT DO NOTHING`, c.ID, c.ClassID)
	r := seededCombatRepository(s.pool, ordinaryCombatSeed)
	original, err := r.Start(ctx, actor, in)
	if err != nil || original.Battle.NPC.HP != update.oldHP {
		t.Fatal("encounter before health seed", original, err)
	}
	hit, err := r.Use(ctx, actor, original.Battle.ID, combat.UseInput{
		CharacterID: c.ID, AbilityID: basicAbilityID(t, ctx, s, c.ID), Key: "strong:hit",
	})
	if err != nil {
		t.Fatal(err)
	}
	damagedHP := hit.Battle.NPC.HPCurrent
	if damagedHP <= 0 || damagedHP >= update.oldHP {
		t.Fatalf("expected a wounded opponent before reseeding, got %d/%d HP", damagedHP, update.oldHP)
	}
	const otherOverrides = `SELECT jsonb_object_agg(location_npc_id,max_hp)::text FROM location_npc_health WHERE location_npc_id<>$1`
	var before, after string
	if err := s.pool.QueryRow(ctx, otherOverrides, placementID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, updatedCatalog); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, otherOverrides, placementID).Scan(&after); err != nil || before != after {
			t.Fatal("reseed changed other placements or custom health", before, after, err)
		}
	}
	r = db.NewCombatRepository(s.pool)
	replay, err := r.Start(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.Battle.ID != original.Battle.ID ||
		replay.Battle.NPC.HP != update.oldHP || replay.Battle.NPC.HPCurrent != damagedHP {
		t.Fatal("previous encounter changed after seed", replay, err)
	}
	retreat, err := r.Retreat(ctx, actor, original.Battle.ID, in.CharacterID)
	if err != nil || retreat.Battle.NPC.HPCurrent != update.oldHP {
		t.Fatal("retreat after seed", retreat, err)
	}
	in.Key = "strong:updated"
	fresh, err := r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Battle.NPC.HP != update.newHP || fresh.Battle.NPC.HPCurrent != update.newHP {
		t.Fatalf("new encounter has %d/%d HP, want %d full HP", fresh.Battle.NPC.HPCurrent, fresh.Battle.NPC.HP, update.newHP)
	}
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
	seeds := testSeedDirectory(t, "", "30_location_npc_health.sql")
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
