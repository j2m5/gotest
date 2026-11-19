package db_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"gotest/internal/ability"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/seed"
)

const startingLoadoutMigration = "20261119000100_starting_loadouts"

func TestStartingLoadoutPreservesCustomClassWithoutWeapon(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "legacy-class")
	in := character.CreateInput{Name: "Legacy recruit"}
	if err := s.pool.QueryRow(ctx, `INSERT INTO classes(code,name,faction_id)
 SELECT 'legacy_class','Legacy class',id FROM factions WHERE code='galactic_republic' RETURNING id,faction_id`).Scan(&in.ClassID, &in.FactionID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO class_roles(class_id,role) VALUES($1,'dd')`, in.ClassID)
	c, err := db.NewCharacterRepository(s.pool).Create(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	var items int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM character_items WHERE character_id=$1`, c.ID).Scan(&items); err != nil || items != 0 {
		t.Fatalf("unexpected gear for custom class: %d, %v", items, err)
	}
}

func TestStartingLoadoutForEveryClass(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "starting-loadout")
	chars := db.NewCharacterRepository(s.pool)
	catalog, err := chars.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names, icons := map[string]bool{}, map[string]bool{}
	for _, class := range catalog.Classes {
		c, err := chars.Create(ctx, actor, character.CreateInput{Name: fmt.Sprintf("Recruit %d", class.ID), FactionID: class.FactionID, ClassID: class.ID})
		if err != nil {
			t.Fatalf("%s: %v", class.Code, err)
		}
		if _, err = chars.SetActive(ctx, actor, &c.ID); err != nil {
			t.Fatal(err)
		}
		gear, err := db.NewEquipmentRepository(s.pool).View(ctx, actor, c.ID)
		if err != nil || gear.Attributes.WeaponDamage != 2 || gear.Attributes.Equipment.ForceTechPower != 4 || gear.Attributes.HP != c.HP {
			t.Fatalf("%s equipment: %+v, %v", class.Code, gear, err)
		}
		var worn int
		for _, slot := range gear.Slots {
			if slot.Item == nil {
				continue
			}
			worn++
			w := slot.Item.Template
			if slot.Code != "main_hand" || w.ClassID != class.ID || w.RequiredLevel != 1 || w.Quality != "standard" || w.WeaponDamage != 2 || names[w.Name] || icons[w.Icon] {
				t.Fatalf("%s starter weapon: %+v", class.Code, w)
			}
			names[w.Name], icons[w.Icon] = true, true
		}
		if worn != 1 {
			t.Fatalf("%s has %d equipped starting items", class.Code, worn)
		}
		skills, err := db.NewAbilityRepository(s.pool).List(ctx, actor, c.ID)
		if err != nil || len(skills.Abilities) != 2 {
			t.Fatalf("%s skills: %+v, %v", class.Code, skills, err)
		}
		first, second := skills.Abilities[0], skills.Abilities[1]
		basic, special := ability.Melee, ability.Force
		switch class.Code {
		case "trooper", "bounty_hunter", "smuggler", "imperial_agent":
			basic, special = ability.Ranged, ability.Tech
		}
		if first.AttackType != basic || first.Damage != 15 || first.MPCost != 10 || second.AttackType != special || second.Damage != 24 || second.MPCost != 16 || second.CooldownMS != 6000 {
			t.Fatalf("%s abilities: %+v", class.Code, skills.Abilities)
		}
	}
}

func TestStartingWeaponBackfillPreservesEquipmentAndIsIssuedOnce(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	startBattle(t, ctx, s, actor, in) // Character 2 is already fighting when the seed arrives.
	mustExec(t, ctx, s, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 1,t.id FROM item_templates t JOIN characters c ON c.class_id=t.class_id WHERE c.id=1 AND t.is_starting_weapon;
 INSERT INTO character_equipment(character_id,slot_code,item_id) SELECT 1,'main_hand',id FROM character_items WHERE character_id=1`)
	apply := func() {
		t.Helper()
		if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
			t.Fatal(err)
		}
	}
	apply()
	const snapshot = `SELECT count(*) FILTER (WHERE i.is_starting_grant),
 count(*) FILTER (WHERE i.is_starting_grant AND e.item_id IS NOT NULL),
 count(*) FILTER (WHERE NOT i.is_starting_grant AND e.item_id IS NOT NULL)
 FROM character_items i LEFT JOIN character_equipment e ON e.item_id=i.id WHERE i.character_id=$1`
	assertState := func(id, equipped, other int) {
		t.Helper()
		var got [3]int
		if err := s.pool.QueryRow(ctx, snapshot, id).Scan(&got[0], &got[1], &got[2]); err != nil || got != [3]int{1, equipped, other} {
			t.Fatalf("character %d: got %v, err %v", id, got, err)
		}
	}
	assertState(1, 0, 1)
	assertState(2, 0, 0)
	assertState(3, 1, 0)
	mustExec(t, ctx, s, `DELETE FROM character_equipment WHERE character_id=3;
 UPDATE character_abilities SET ready_at='2099-01-01' WHERE character_id=3`)
	apply()
	assertState(1, 0, 1)
	assertState(2, 0, 0)
	assertState(3, 0, 0)
	var preserved, listed int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_abilities WHERE character_id=3 AND ready_at='2099-01-01'),
 (SELECT count(*) FROM item_templates w WHERE w.is_starting_weapon AND
 (EXISTS (SELECT FROM merchant_buy_prices p WHERE p.item_template_id=w.id)
 OR EXISTS (SELECT FROM merchant_offers o WHERE o.item_template_id=w.id)
 OR EXISTS (SELECT FROM loot_table_entries l WHERE l.item_template_id=w.id)))`).Scan(&preserved, &listed); err != nil || preserved != 1 || listed != 0 {
		t.Fatalf("cooldowns=%d, starter weapons in trade or loot=%d, err=%v", preserved, listed, err)
	}
}

func TestTrooperStartingWeaponAndTechAbilityInCombat(t *testing.T) {
	s, ctx, _, actor, in := combatFixture(t)
	in.CharacterID = 3
	mustExec(t, ctx, s, `UPDATE location_npcs SET level=1,rank='normal' WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, in.NPCSpawnID)
	mustExec(t, ctx, s, `SELECT grant_starting_weapon(3);
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=3`)
	skills, err := db.NewAbilityRepository(s.pool).List(ctx, actor, 3)
	if err != nil || len(skills.Abilities) != 2 {
		t.Fatalf("skills: %+v, err %v", skills, err)
	}
	r := seededCombatRepository(s.pool, ordinaryCombatSeed)
	b, err := r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE battle_executions SET next_action_at=clock_timestamp()+interval '1 minute' WHERE battle_id=$1`, b.Battle.ID)
	special := combat.UseInput{CharacterID: 3, AbilityID: skills.Abilities[1].ID, Key: "tech"}
	basic := combat.UseInput{CharacterID: 3, AbilityID: skills.Abilities[0].ID, Key: "shot"}
	if _, err = r.Use(ctx, actor, b.Battle.ID, special); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Use(ctx, actor, b.Battle.ID, basic); !errors.Is(err, ability.ErrGlobalCooldown) {
		t.Fatal("shared cooldown", err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET global_cooldown_ready_at=clock_timestamp()-interval '1 second' WHERE id=3`)
	if _, err = r.Use(ctx, actor, b.Battle.ID, combat.UseInput{CharacterID: 3, AbilityID: special.AbilityID, Key: "too-soon"}); !errors.Is(err, ability.ErrCooldown) {
		t.Fatal("personal cooldown", err)
	}
	if _, err = r.Use(ctx, actor, b.Battle.ID, basic); err != nil {
		t.Fatal(err)
	}
	result, err := r.Use(ctx, actor, b.Battle.ID, special)
	if err != nil || !result.Replayed {
		t.Fatal("retry", result, err)
	}
	view, err := r.View(ctx, actor, b.Battle.ID, 3, 0)
	if err != nil || len(view.Events) < 3 {
		t.Fatal(view, err)
	}
	tech, shot := view.Events[1], view.Events[2]
	if tech.AttackType != ability.Tech || shot.AttackType != ability.Ranged || tech.Damage != 30 || shot.Damage != 22 || tech.CharacterMP-shot.CharacterMP != 10 {
		t.Fatalf("wrong weapon or tech effect: %+v %+v", tech, shot)
	}
}
