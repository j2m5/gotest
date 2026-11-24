package db_test

import (
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/seed"
	"gotest/internal/world"
)

const placementExperienceMigration = "20261121000100_placement_experience"

func TestCapitalPlacementBattleRewards(t *testing.T) {
	for _, target := range []struct {
		characterID                int
		planet, location, template string
		level, hp, xp, credits     int
	}{
		{2, "coruscant", "workshop_quarter", "rogue_loader", 16, 200, 100, 48},
		{1, "dromund_kaas", "quarry_trails", "damaged_drill_droid", 16, 200, 100, 48},
		{2, "coruscant", "lower_markets", "contraband_guard", 21, 300, 270, 63},
		{1, "dromund_kaas", "storm_marshes", "swamp_predator", 21, 300, 270, 63},
		{2, "coruscant", "abandoned_factories", "rogue_loader", 26, 360, 430, 78},
		{1, "dromund_kaas", "forgotten_ruins", "tomb_raider", 26, 360, 430, 78},
		{2, "coruscant", "transit_tunnels", "tunnel_beast", 31, 420, 770, 93},
		{1, "dromund_kaas", "shadow_gorges", "cave_predator", 31, 420, 770, 93},
		{2, "coruscant", "power_sublevels", "rogue_sentry", 36, 480, 1200, 108},
		{1, "dromund_kaas", "ancient_catacombs", "tomb_raider", 36, 480, 1200, 108},
		{2, "coruscant", "sealed_sectors", "tunnel_beast", 41, 540, 2200, 123},
		{1, "dromund_kaas", "ritual_grounds", "secret_cultist", 41, 540, 2200, 123},
		{2, "coruscant", "deep_underlevels", "tunnel_beast", 46, 600, 4500, 138},
		{1, "dromund_kaas", "sealed_sanctum", "guardian_droid", 46, 600, 4500, 138},
	} {
		t.Run(target.location, func(t *testing.T) {
			s, ctx := characterTestStorage(t, true)
			actor := repositoryActor(t, ctx, s, 1, "capital-rewards")
			r := seededCombatRepository(s.pool, ordinaryCombatSeed)
			mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id
 WHERE c.id=$1 ON CONFLICT DO NOTHING`, target.characterID)
			c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &target.characterID)
			if err != nil {
				t.Fatal(err)
			}
			in := combat.StartInput{CharacterID: c.ID, Key: "capital:start"}
			var placementID int
			err = s.pool.QueryRow(ctx, `SELECT n.id, l.id, s.id FROM planets p
 JOIN locations l ON l.planet_id=p.id JOIN location_npcs n ON n.location_id=l.id
 JOIN npc_templates t ON t.id=n.npc_template_id JOIN npc_spawns s ON s.location_npc_id=n.id
 WHERE p.code=$1 AND l.code=$2 AND n.code='normal' AND t.code=$3 AND s.slot=1`,
				target.planet, target.location, target.template).Scan(&placementID, &in.LocationID, &in.NPCSpawnID)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.NewWorldRepository(s.pool).Move(ctx, actor, world.MoveInput{CharacterID: c.ID, FromLocationID: c.LocationID, LocationID: in.LocationID})
			if err != nil {
				t.Fatal(err)
			}
			start, err := r.Start(ctx, actor, in)
			if err != nil {
				t.Fatal(err)
			}
			b := start.Battle
			var xp, credits int
			if err := s.pool.QueryRow(ctx, `SELECT (rules->>'experience')::int,(rules->>'credits')::int
 FROM battle_executions WHERE battle_id=$1`, b.ID).Scan(&xp, &credits); err != nil {
				t.Fatal(err)
			}
			if b.NPC.Level != target.level || b.NPC.HP != target.hp || xp != target.xp || credits != target.credits {
				t.Fatalf("level %d, HP %d, XP %d, credits %d", b.NPC.Level, b.NPC.HP, xp, credits)
			}
			// A running encounter awards its saved value even if the catalog changes.
			mustExec(t, ctx, s, `UPDATE location_npcs SET experience_reward=97 WHERE id=$1`, placementID)
			skill := basicAbilityID(t, ctx, s, c.ID)
			mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, skill)
			cast := combat.UseInput{CharacterID: c.ID, AbilityID: skill, Key: "capital:win"}
			won, err := r.Use(ctx, actor, b.ID, cast)
			if err != nil || won.Battle.Status != combat.Won || won.Character.Experience != c.Experience+target.xp {
				t.Fatal("victory reward", won, err)
			}
			replay, err := r.Use(ctx, actor, b.ID, cast)
			if err != nil || !replay.Replayed || replay.Character.Experience != won.Character.Experience {
				t.Fatal("replayed reward", replay, err)
			}
			view, err := r.View(ctx, actor, b.ID, c.ID, 0)
			if err != nil || len(view.Events) < 2 {
				t.Fatal(view, err)
			}
			last := view.Events[len(view.Events)-1]
			if last.Kind != "won" || last.Experience != int64(target.xp) || last.Credits != int64(target.credits) {
				t.Fatal(last)
			}
		})
	}
}

func TestPlacementExperienceMigrationAndReseed(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, placementExperienceMigration)
	for _, dir := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, placementExperienceMigration+"."+dir+".sql")
	}
	seeds := testSeedDirectory(t, "", "32_capital_droid_rewards.sql")
	if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
		t.Fatal(err)
	}
	const counts = `SELECT count(*),count(*) FILTER (WHERE n.experience_reward=$1 AND h.max_hp=$2)
 FROM location_npcs n LEFT JOIN location_npc_health h ON h.location_npc_id=n.id WHERE n.experience_reward IS NOT NULL`
	check := func(xp, hp int) {
		t.Helper()
		var total, matching int
		if err := s.pool.QueryRow(ctx, counts, xp, hp).Scan(&total, &matching); err != nil || total != 2 || matching != 2 {
			t.Fatalf("placements with XP %d and HP %d: %d of %d, %v", xp, hp, matching, total, err)
		}
	}
	check(100, 200)
	_, err := s.pool.Exec(ctx, `UPDATE location_npcs SET experience_reward=0 WHERE experience_reward IS NOT NULL`)
	requireConstraint(t, err, "23514", "location_npcs_experience_reward_check")
	mustExec(t, ctx, s, `UPDATE location_npc_health SET max_hp=207 WHERE location_npc_id IN
 (SELECT id FROM location_npcs WHERE experience_reward IS NOT NULL)`)
	mustExec(t, ctx, s, `UPDATE location_npcs SET experience_reward=97 WHERE experience_reward IS NOT NULL`)
	if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
		t.Fatal(err)
	}
	check(97, 207)
}

func TestCapitalLevel21ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "35_capital_trophy_bracers.sql", afterSeed: "36_capital_normal_21_experience.sql",
		republicLocation: "lower_markets", empireLocation: "storm_marshes", oldXP: 105, newXP: 270,
	})
}

func TestCapitalLevel26ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "40_capital_trophy_belts.sql", afterSeed: "41_capital_normal_26_experience.sql",
		republicLocation: "abandoned_factories", empireLocation: "forgotten_ruins", oldXP: 130, newXP: 430,
	})
}

func TestCapitalLevel31ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "44_capital_trophy_helmets.sql", afterSeed: "45_capital_normal_31_experience.sql",
		republicLocation: "transit_tunnels", empireLocation: "shadow_gorges", oldXP: 155, newXP: 770,
	})
}

func TestCapitalLevel36ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "48_capital_trophy_gloves_30.sql", afterSeed: "49_capital_normal_36_experience.sql",
		republicLocation: "power_sublevels", empireLocation: "ancient_catacombs", oldXP: 180, newXP: 1200,
	})
}

func TestCapitalLevel41ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "52_capital_trophy_chests_35.sql", afterSeed: "53_capital_normal_41_experience.sql",
		republicLocation: "sealed_sectors", empireLocation: "ritual_grounds", oldXP: 205, newXP: 2200,
	})
}

func TestCapitalLevel46ExperienceUpgrade(t *testing.T) {
	checkCapitalExperienceUpgrade(t, experienceUpgrade{
		beforeSeed: "56_capital_trophy_belts_40.sql", afterSeed: "57_capital_normal_46_experience.sql",
		republicLocation: "deep_underlevels", empireLocation: "sealed_sanctum", oldXP: 230, newXP: 4500,
	})
}

func TestCapitalLevel46VictoryClampsExperienceAtCap(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	err := s.pool.QueryRow(ctx, `SELECT n.location_id,sp.id FROM location_npcs n
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN npc_spawns sp ON sp.location_npc_id=n.id
 WHERE p.code='coruscant' AND l.code='deep_underlevels' AND n.code='normal' AND sp.slot=1`).Scan(&in.LocationID, &in.NPCSpawnID)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1,level=49,
 experience=(SELECT experience_required-100 FROM levels WHERE level=50) WHERE id=2`, in.LocationID)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT 2,ability_id FROM class_abilities WHERE class_id=(SELECT class_id FROM characters WHERE id=2) ON CONFLICT DO NOTHING`)
	f := executionFixture{s: s, ctx: ctx, actor: actor, in: in, r: seededCombatRepository(s.pool, ordinaryCombatSeed)}
	f.abilityID = basicAbilityID(t, ctx, s, 2)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	start, err := f.r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = start.Battle
	var savedXP int
	if err := s.pool.QueryRow(ctx, `SELECT (rules->>'experience')::int FROM battle_executions WHERE battle_id=$1`, f.battle.ID).Scan(&savedXP); err != nil || savedXP != 4500 {
		t.Fatalf("saved XP=%d: %v", savedXP, err)
	}
	won, err := f.cast("capital-cap:win")
	if err != nil || won.Battle.Status != combat.Won || won.Character.Level != 50 || won.Character.Experience != start.Character.Experience+100 {
		t.Fatal("capped victory", won, err)
	}
	view := f.view(t)
	last := view.Events[len(view.Events)-1]
	if last.Experience != 100 || last.Credits != 138 {
		t.Fatal("capped victory event", last)
	}
	replay, err := f.cast("capital-cap:win")
	if err != nil || !replay.Replayed || replay.Character.Experience != won.Character.Experience {
		t.Fatal("capped victory replay", replay, err)
	}
}

type experienceUpgrade struct {
	beforeSeed, afterSeed            string
	republicLocation, empireLocation string
	oldXP, newXP                     int
}

func checkCapitalExperienceUpgrade(t *testing.T, upgrade experienceUpgrade) {
	t.Helper()
	s, ctx := characterTestStorageThroughSeed(t, "", upgrade.beforeSeed)
	var placement, secondSpawn int
	in := combat.StartInput{CharacterID: 2, Key: "rewards:before"}
	err := s.pool.QueryRow(ctx, `SELECT n.id,l.id,min(sp.id),max(sp.id)
 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN npc_spawns sp ON sp.location_npc_id=n.id
 WHERE p.code='coruscant' AND l.code=$1 AND n.code='normal' GROUP BY n.id,l.id`, upgrade.republicLocation).
		Scan(&placement, &in.LocationID, &in.NPCSpawnID, &secondSpawn)
	if err != nil || in.NPCSpawnID == secondSpawn {
		t.Fatal("expected two normal NPC spawns", upgrade.republicLocation, err)
	}
	mustExec(t, ctx, s, `UPDATE location_npcs n SET experience_reward=211 FROM locations l JOIN planets p ON p.id=l.planet_id
 WHERE n.location_id=l.id AND p.code='dromund_kaas' AND l.code=$1 AND n.code='normal'`, upgrade.empireLocation)
	mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT location_id,npc_template_id,'another_guard',4,level,rank FROM location_npcs WHERE id=$1`, placement)
	const otherRewards = `SELECT coalesce(jsonb_object_agg(id,experience_reward),'{}')::text
 FROM location_npcs WHERE id<>$1 AND experience_reward IS NOT NULL`
	var before, after string
	if err := s.pool.QueryRow(ctx, otherRewards, placement).Scan(&before); err != nil {
		t.Fatal(err)
	}
	actor := repositoryActor(t, ctx, s, 1, "experience-upgrade")
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=2`, in.LocationID)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT 2,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2 ON CONFLICT DO NOTHING`)
	basic := basicAbilityID(t, ctx, s, in.CharacterID)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, basic)
	repo := seededCombatRepository(s.pool, ordinaryCombatSeed)
	original, err := repo.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	seeds := testSeedDirectory(t, "", upgrade.afterSeed)
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, otherRewards, placement).Scan(&after); err != nil || before != after {
			t.Fatal("other placements or custom XP changed on reseed", before, after, err)
		}
	}
	replay, err := repo.Start(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.Battle.ID != original.Battle.ID {
		t.Fatal("lost existing encounter on upgrade", replay, err)
	}
	won, err := repo.Use(ctx, actor, original.Battle.ID, combat.UseInput{CharacterID: in.CharacterID, AbilityID: basic, Key: "rewards:old-win"})
	if err != nil || won.Battle.Status != combat.Won || won.Character.Experience != original.Character.Experience+upgrade.oldXP {
		t.Fatalf("battle started before upgrade must award %d XP: %+v, %v", upgrade.oldXP, won, err)
	}
	in.Key, in.NPCSpawnID = "rewards:after", secondSpawn
	fresh, err := repo.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	var xp int
	if err := s.pool.QueryRow(ctx, `SELECT (rules->>'experience')::int FROM battle_executions WHERE battle_id=$1`, fresh.Battle.ID).Scan(&xp); err != nil || xp != upgrade.newXP {
		t.Fatalf("new encounter XP = %d, want %d: %v", xp, upgrade.newXP, err)
	}
}
