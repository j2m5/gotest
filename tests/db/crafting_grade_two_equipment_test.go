package db_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/wallet"
)

func TestCraftingGradeTwoChestCatalog(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var recipes, items, names, icons int
	err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT r.id),count(*),count(DISTINCT t.name),count(DISTINCT t.icon)
 FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
 JOIN craft_recipe_outputs o ON o.recipe_id=r.id JOIN item_templates t ON t.id=o.item_template_id
 JOIN classes c ON c.id=t.class_id JOIN item_templates model ON model.code=c.code||'_field_chest'
 WHERE r.grade=2 AND r.min_skill=2 AND t.slot='chest' AND t.required_level=20 AND t.icon=model.icon
 AND t.code='craft_'||r.code||'_'||c.code
 AND p.code=CASE WHEN c.code IN ('jedi_knight','jedi_consular','sith_warrior','sith_inquisitor') THEN 'synthweaving' ELSE 'armormech' END
 AND ((r.source='trainer' AND r.price_credits=15 AND r.duration_seconds=180 AND t.quality='prototype'
       AND (t.mastery,t.endurance,t.power,t.armor_rating)=(12,14,3,43))
   OR (r.source='discovery' AND r.price_credits=0 AND r.duration_seconds=210 AND t.quality='artifact'
       AND (t.mastery,t.endurance,t.power,t.armor_rating)=(12,15,3,44)))`).Scan(&recipes, &items, &names, &icons)
	if err != nil || recipes != 4 || items != 16 || names != 16 || icons != 8 {
		t.Fatalf("grade 2 chests: %d recipes, %d items, %d names, %d class icons, %v", recipes, items, names, icons, err)
	}
}

func TestCraftingGradeTwoAccessoryCatalog(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var recipes, items, names, icons int
	err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT r.id),count(*),count(DISTINCT t.name),count(DISTINCT t.icon)
 FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
 JOIN craft_recipe_outputs o ON o.recipe_id=r.id JOIN item_templates t ON t.id=o.item_template_id
 JOIN classes c ON c.id=t.class_id
 JOIN item_templates model ON model.code='craft_'||p.code||'_'||r.source||'_'||c.code
 WHERE r.grade=2 AND r.min_skill=2 AND t.required_level=20 AND t.icon=model.icon
 AND t.code='craft_'||r.code||'_'||c.code AND (t.source_url,t.source_id)=(model.source_url,model.source_id)
 AND ((r.source='trainer' AND r.price_credits=15 AND r.duration_seconds=180 AND t.quality='prototype')
   OR (r.source='discovery' AND r.price_credits=0 AND r.duration_seconds=210 AND t.quality='artifact'))
 AND ((p.code='cybertech' AND t.slot='ear' AND (t.mastery,t.endurance,t.power)=(CASE r.source WHEN 'trainer' THEN 3 ELSE 4 END,0,4))
   OR (p.code='biochem' AND t.slot='implant' AND (t.mastery,t.endurance,t.power)=(4,CASE r.source WHEN 'trainer' THEN 3 ELSE 4 END,0)))`).Scan(&recipes, &items, &names, &icons)
	if err != nil || recipes != 4 || items != 32 || names != 32 || icons != 4 {
		t.Fatalf("grade 2 accessories: %d recipes, %d items, %d names, %d icons, %v", recipes, items, names, icons, err)
	}
}

func TestCraftingGradeTwoEquipmentProgression(t *testing.T) {
	const chestSeed = "65_crafting_grade_two_chests.sql"
	const accessorySeed = "66_crafting_grade_two_accessories.sql"
	type resource struct{ profession, gradeOne, gradeTwo string }
	scrap := resource{"scavenging", "desh", "bronzium"}
	metal := resource{"underworld_trading", "terenthium", "mullinine"}
	for _, tc := range []struct {
		profession, class, slot, seed string
		primary, secondary            resource
	}{
		{"armormech", "bounty_hunter", "chest", chestSeed, scrap, metal},
		{"synthweaving", "sith_warrior", "chest", chestSeed, resource{"archaeology", "rubat", "nextor"}, metal},
		{"cybertech", "sith_warrior", "ear", accessorySeed, scrap, resource{"slicing", "power_tube", "augmentation_chip"}},
		{"biochem", "sith_warrior", "implant_1", accessorySeed, resource{"bioanalysis", "cell_fiber", "genetic_anomaly"}, resource{"diplomacy", "alien_blood", "molecular_programmer"}},
	} {
		t.Run(tc.profession, func(t *testing.T) {
			s, ctx, a, _ := merchantFixture(t, 118)
			r := db.NewCraftingRepository(s.pool)
			for _, p := range []string{tc.profession, tc.primary.profession, tc.secondary.profession} {
				craftLearn(t, r, s, ctx, a, "profession", p)
			}
			craftLearn(t, r, s, ctx, a, "recipe", tc.profession+"_trainer")
			// Force one discovery from a grade 2 mission in the second support profession.
			if _, err := s.pool.Exec(ctx, `UPDATE craft_missions SET min_yield=4,max_yield=4,
 discovery_bp=CASE WHEN code=$1 THEN 10000 ELSE 0 END`, "collect_"+tc.secondary.gradeTwo); err != nil {
				t.Fatal(err)
			}
			finish := func(in crafting.StartInput) {
				t.Helper()
				if _, err := r.Start(ctx, a, in); err != nil {
					t.Fatalf("start %s: %v", in.RequestID, err)
				}
				craftDue(t, s, ctx)
				if ok, err := r.DeliverOne(ctx); err != nil || !ok {
					t.Fatalf("deliver %s: %t %v", in.RequestID, ok, err)
				}
			}
			gather := func(code, key string, price int) {
				t.Helper()
				finish(crafting.StartInput{CharacterID: 1, Kind: "mission", RequestID: key, ExpectedPrice: price,
					TargetID: craftID(t, s, ctx, "mission", "collect_"+code)})
			}
			makeItem := func(suffix string) int {
				t.Helper()
				recipe := tc.profession + suffix
				item := craftID(t, s, ctx, "item", "craft_"+recipe+"_"+tc.class)
				finish(crafting.StartInput{CharacterID: 1, Kind: "craft", RequestID: "craft-" + recipe,
					TargetID: craftID(t, s, ctx, "recipe", recipe), ItemTemplateID: item})
				return item
			}
			gather(tc.primary.gradeOne, "first", 5)
			gather(tc.secondary.gradeOne, "old-secondary", 5)
			makeItem("_trainer")
			_, err := r.Train(ctx, a, crafting.TrainInput{CharacterID: 1, Kind: "recipe", ExpectedPrice: 15,
				RequestID: "train-equipment", TargetID: craftID(t, s, ctx, "recipe", tc.profession+"_grade2_trainer")})
			if err != nil {
				t.Fatal(err)
			}
			gather(tc.primary.gradeTwo, "primary", 15)
			gather(tc.secondary.gradeTwo, "secondary", 15)
			makeItem("_grade2_trainer")
			gather(tc.primary.gradeTwo, "primary-again", 15)
			gather(tc.primary.gradeTwo, "primary-last", 15)
			gather(tc.secondary.gradeTwo, "secondary-again", 15)
			rare := makeItem("_grade2_discovery")

			seed, err := os.ReadFile(filepath.Join("..", "..", "seeds", tc.seed))
			if err != nil {
				t.Fatal(err)
			}
			mustExec(t, ctx, s, string(seed))
			balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
			var old, secondary, discoveries, chance int
			err = s.pool.QueryRow(ctx, `SELECT
 (SELECT quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE character_id=1 AND m.code=$1),
 (SELECT quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE character_id=1 AND m.code=$2),
 (SELECT count(discovered_recipe_id) FROM craft_jobs WHERE character_id=1),
 (SELECT discovery_bp FROM craft_missions WHERE code='collect_'||$2)`, tc.secondary.gradeOne, tc.secondary.gradeTwo).Scan(&old, &secondary, &discoveries, &chance)
			if err != nil || balance != 0 || old != 1 || secondary != 2 || discoveries != 1 || chance != 10000 {
				t.Fatal("after crafting and reseeding", balance, old, secondary, discoveries, chance, err)
			}
			var id int64
			if err = s.pool.QueryRow(ctx, "SELECT id FROM character_items WHERE character_id=1 AND item_template_id=$1", rare).Scan(&id); err != nil {
				t.Fatal(err)
			}
			gear := db.NewEquipmentRepository(s.pool)
			view, err := gear.View(ctx, a, 1)
			if err != nil {
				t.Fatal(err)
			}
			change := equipment.Change{CharacterID: 1, Slot: tc.slot, ItemID: &id, ExpectedRevision: view.Revision}
			if tc.class == "sith_warrior" {
				mustExec(t, ctx, s, "UPDATE characters SET level=19 WHERE id=1")
				if _, err = gear.Change(ctx, a, change); !errors.Is(err, equipment.ErrLevelRequired) {
					t.Fatal("equip below level 20", err)
				}
			}
			mustExec(t, ctx, s, "UPDATE characters SET level=20 WHERE id=1")
			if tc.class != "sith_warrior" {
				if _, err = gear.Change(ctx, a, change); !errors.Is(err, equipment.ErrIncompatible) {
					t.Fatal("wear another class's armor", err)
				}
				return
			}
			if _, err = gear.Change(ctx, a, change); err != nil {
				t.Fatal("equip level 20 item", err)
			}
		})
	}
}
