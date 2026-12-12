package db_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/wallet"
)

func TestCraftingGradeOneCatalog(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var crafts, gathering, missions, paid, materials, base, rare, outputs int
	err := s.pool.QueryRow(ctx, `SELECT
      (SELECT count(*) FROM craft_professions WHERE kind='crafting'),
      (SELECT count(*) FROM craft_professions WHERE kind='gathering'),
      (SELECT count(*) FROM craft_professions WHERE kind='mission'),
      (SELECT count(*) FROM craft_missions WHERE grade=1 AND price_credits=5 AND duration_seconds=60 AND min_yield=2 AND max_yield=4),
      (SELECT count(DISTINCT material_id) FROM craft_missions WHERE grade=1),
      (SELECT count(*) FROM craft_recipes WHERE grade=1 AND source='trainer'),
      (SELECT count(*) FROM craft_recipes WHERE grade=1 AND source='discovery'),
      (SELECT count(*) FROM craft_recipe_outputs o JOIN craft_recipes r ON r.id=o.recipe_id WHERE r.grade=1)`).Scan(&crafts, &gathering, &missions, &paid, &materials, &base, &rare, &outputs)
	if err != nil || [7]int{crafts, gathering, missions, paid, materials, base, rare} != [7]int{6, 4, 4, 8, 8, 6, 6} || outputs != 64 {
		t.Fatalf("grade one catalog: %v; got %v outputs %d", err, []int{crafts, gathering, missions, paid, materials, base, rare}, outputs)
	}
	var invalid int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM craft_recipes r WHERE r.grade=1 AND (
      (SELECT count(*) FROM craft_recipe_ingredients g JOIN craft_missions m ON m.material_id=g.material_id AND m.grade=r.grade WHERE g.recipe_id=r.id)<>2 OR
      NOT EXISTS(SELECT 1 FROM craft_recipe_outputs x JOIN item_templates t ON t.id=x.item_template_id WHERE x.recipe_id=r.id AND t.quality=CASE r.source WHEN 'trainer' THEN 'prototype' ELSE 'artifact' END))`).Scan(&invalid); err != nil || invalid != 0 {
		t.Fatalf("uncraftable recipes: %d %v", invalid, err)
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT t.icon FROM craft_recipe_outputs o JOIN item_templates t ON t.id=o.item_template_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var icon string
		if err = rows.Scan(&icon); err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(icon))); err != nil {
			t.Fatal(err)
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestCraftingCatalogReseedAndMigrationPreserveProgress(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 30)
	const migration = "20261129000200_crafting"
	executeMigration(t, ctx, s, migration+".down.sql")
	executeMigration(t, ctx, s, migration+".up.sql")
	seed, err := os.ReadFile(filepath.Join("..", "..", "seeds", "63_crafting_grade_one.sql"))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, string(seed))
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "artifice")
	craftLearn(t, r, s, ctx, a, "recipe", "artifice_trainer")
	mustExec(t, ctx, s, `UPDATE craft_missions SET price_credits=7 WHERE code='collect_rubat';
 UPDATE item_templates SET weapon_damage=19 WHERE code='craft_artifice_trainer_sith_warrior'`)
	mustExec(t, ctx, s, string(seed))
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err = conn.Exec(ctx, migrationSQL(t, migration+".down.sql")); err == nil || !strings.Contains(err.Error(), "crafting progress exists") {
		t.Fatalf("rolled back paid work: %v", err)
	}
	if _, err = conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var price, damage, known, outputs int
	err = conn.QueryRow(ctx, `SELECT (SELECT price_credits FROM craft_missions WHERE code='collect_rubat'),
 (SELECT weapon_damage FROM item_templates WHERE code='craft_artifice_trainer_sith_warrior'),
 (SELECT count(*) FROM character_recipes WHERE character_id=1), (SELECT count(*) FROM craft_recipe_outputs)`).Scan(&price, &damage, &known, &outputs)
	if err != nil || price != 7 || damage != 19 || known != 1 || outputs != 64 {
		t.Fatal(price, damage, known, outputs, err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 22 {
		t.Fatalf("reseed or rollback changed balance: %d", balance)
	}
}

func TestCraftingBalanceMatchesTrophiesAndBothWornImplants(t *testing.T) {
	s, ctx, a, _, _ := equipmentFixture(t)
	var weapons, chests int
	err := s.pool.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM craft_recipe_outputs o JOIN item_templates b ON b.id=o.item_template_id
 JOIN classes c ON c.id=b.class_id
 JOIN item_templates trophy ON trophy.code=c.code||'_trophy_weapon'
 JOIN item_templates shop ON shop.code=c.code||'_field_weapon'
 JOIN item_templates next ON next.code=c.code||'_field_weapon_15'
 JOIN item_templates rare ON rare.code=replace(b.code,'_trainer_','_discovery_')
 WHERE b.quality='prototype' AND b.slot='main_hand' AND b.required_level=5
 AND (b.weapon_damage,b.force_tech_power)=(6,12) AND (b.weapon_damage,b.force_tech_power)=(trophy.weapon_damage,trophy.force_tech_power)
 AND (shop.weapon_damage,shop.force_tech_power)=(4,8) AND (rare.weapon_damage,rare.force_tech_power)=(7,14)
 AND rare.weapon_damage<next.weapon_damage AND rare.force_tech_power<next.force_tech_power),
 (SELECT count(*) FROM craft_recipe_outputs o JOIN item_templates b ON b.id=o.item_template_id JOIN classes c ON c.id=b.class_id
 JOIN item_templates trophy ON trophy.code=c.code||'_starter_chest' JOIN item_templates rare ON rare.code=replace(b.code,'_trainer_','_discovery_')
 WHERE b.slot='chest' AND b.quality='prototype' AND b.required_level=10
 AND (b.mastery,b.endurance,b.power,b.armor_rating)=(trophy.mastery,trophy.endurance,trophy.power,trophy.armor_rating)
 AND rare.mastery>b.mastery AND rare.endurance>b.endurance AND rare.armor_rating>b.armor_rating)`).Scan(&weapons, &chests)
	if err != nil || weapons != 8 || chests != 8 {
		t.Fatalf("balanced classes: weapons %d, chests %d, %v", weapons, chests, err)
	}
	service := equipment.NewService(db.NewEquipmentRepository(s.pool))
	view, err := service.View(ctx, a, 1)
	if err != nil {
		t.Fatal(err)
	}
	base := view.Attributes.Total
	for _, expected := range []struct {
		suffix                           string
		level, mastery, endurance, power int
	}{
		{"trainer", 10, 6, 4, 2}, {"discovery", 10, 9, 6, 3},
		{"grade2_trainer", 20, 11, 6, 4}, {"grade2_discovery", 20, 12, 8, 4},
		{"grade3_trainer", 30, 14, 8, 5}, {"grade3_discovery", 30, 15, 11, 5},
		{"grade4_trainer", 40, 18, 11, 5}, {"grade4_discovery", 40, 18, 14, 6},
		{"grade5_trainer", 49, 21, 15, 6}, {"grade5_discovery", 49, 22, 17, 7},
	} {
		if _, err := s.pool.Exec(ctx, "UPDATE characters SET level=$1 WHERE id=1", expected.level); err != nil {
			t.Fatal(err)
		}
		for _, part := range []struct{ slot, prof string }{{"implant_1", "biochem"}, {"implant_2", "biochem"}, {"ear", "cybertech"}} {
			var id int64
			code := "craft_" + part.prof + "_" + expected.suffix + "_sith_warrior"
			if err = s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 1,id FROM item_templates WHERE code=$1 RETURNING id`, code).Scan(&id); err != nil {
				t.Fatal(err)
			}
			view, err = service.Change(ctx, a, equipment.Change{CharacterID: 1, Slot: part.slot, ItemID: &id, ExpectedRevision: view.Revision})
			if err != nil {
				t.Fatal(err)
			}
		}
		total := view.Attributes.Total
		if total.Mastery-base.Mastery != expected.mastery || total.Endurance-base.Endurance != expected.endurance || total.Power-base.Power != expected.power {
			t.Fatalf("%s: base %+v, equipped %+v", expected.suffix, base, total)
		}
	}
}
