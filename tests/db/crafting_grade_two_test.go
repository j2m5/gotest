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

const secondWeaponSeed = "64_crafting_grade_two_weapons.sql"

func TestCraftingGradeTwoCatalog(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var missions, professions, recipes, weapons, models int
	err := s.pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT m.profession_id)
 FROM craft_missions j JOIN craft_materials m ON m.id=j.material_id
 WHERE j.grade=2 AND m.grade=2 AND j.min_skill=2 AND j.price_credits=15 AND j.duration_seconds=90
 AND (j.min_yield,j.max_yield,j.discovery_bp)=(2,4,500)`).Scan(&missions, &professions)
	if err != nil || missions != 8 || professions != 8 {
		t.Fatalf("grade 2 gathering: %d missions for %d professions, %v", missions, professions, err)
	}
	err = s.pool.QueryRow(ctx, `SELECT count(DISTINCT r.id),count(*),count(DISTINCT it.icon)
 FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id JOIN craft_recipe_outputs o ON o.recipe_id=r.id
 JOIN item_templates it ON it.id=o.item_template_id JOIN classes c ON c.id=it.class_id
 JOIN item_templates trophy ON trophy.code=c.code||'_trophy_weapon_15'
 WHERE r.grade=2 AND r.min_skill=2 AND it.slot='main_hand' AND it.required_level=15 AND it.icon=trophy.icon
 AND p.code=CASE WHEN c.code IN ('jedi_knight','jedi_consular','sith_warrior','sith_inquisitor') THEN 'artifice' ELSE 'armstech' END
 AND ((r.source='trainer' AND it.quality='prototype' AND (it.weapon_damage,it.force_tech_power)=(trophy.weapon_damage,trophy.force_tech_power) AND r.price_credits=15 AND r.duration_seconds=150)
 OR (r.source='discovery' AND it.quality='artifact' AND (it.weapon_damage,it.force_tech_power)=(13,26) AND r.price_credits=0 AND r.duration_seconds=180))`).Scan(&recipes, &weapons, &models)
	if err != nil || recipes != 4 || weapons != 16 || models != 8 {
		t.Fatalf("grade 2 class weapons: %d recipes, %d weapons, %d appearances, %v", recipes, weapons, models, err)
	}
	rows, err := s.pool.Query(ctx, `SELECT r.code,string_agg(m.code||'='||g.quantity,',' ORDER BY m.code)
 FROM craft_recipes r JOIN craft_recipe_ingredients g ON g.recipe_id=r.id JOIN craft_materials m ON m.id=g.material_id
 WHERE r.grade=2 GROUP BY r.id ORDER BY r.code`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := map[string]string{
		"armstech_grade2_trainer":       "bronzium=3,nylasteel=1,plastifiber=2",
		"armstech_grade2_discovery":     "bronzium=6,nylasteel=1,plastifiber=4",
		"artifice_grade2_trainer":       "fire_node=1,marilite=2,nextor=3",
		"artifice_grade2_discovery":     "fire_node=1,marilite=4,nextor=6",
		"armormech_grade2_trainer":      "bronzium=3,mullinine=2,terenthium=1",
		"armormech_grade2_discovery":    "bronzium=6,mullinine=4,terenthium=1",
		"synthweaving_grade2_trainer":   "mullinine=2,nextor=3,terenthium=1",
		"synthweaving_grade2_discovery": "mullinine=4,nextor=6,terenthium=1",
		"cybertech_grade2_trainer":      "augmentation_chip=2,bronzium=3,power_tube=1",
		"cybertech_grade2_discovery":    "augmentation_chip=4,bronzium=6,power_tube=1",
		"biochem_grade2_trainer":        "alien_blood=1,genetic_anomaly=3,molecular_programmer=2",
		"biochem_grade2_discovery":      "alien_blood=1,genetic_anomaly=6,molecular_programmer=4",
	}
	for rows.Next() {
		var recipe, ingredients string
		if err = rows.Scan(&recipe, &ingredients); err != nil {
			t.Fatal(err)
		}
		if want[recipe] != ingredients {
			t.Fatalf("%s consumes %s, expected %s", recipe, ingredients, want[recipe])
		}
		delete(want, recipe)
	}
	if err = rows.Err(); err != nil || len(want) != 0 {
		t.Fatal("missing grade 2 recipes", want, err)
	}
}

func TestCraftingGradeTwoUnlocksFromExistingProgress(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "63_crafting_grade_one.sql")
	a := repositoryActor(t, ctx, s, 1, "craft-grade-two")
	mustExec(t, ctx, s, "UPDATE users SET character_id=1 WHERE id=1")
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, 120, "craft-funds")); err != nil {
		t.Fatal(err)
	}
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"artifice", "archaeology", "treasure_hunting"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	craftLearn(t, r, s, ctx, a, "recipe", "artifice_trainer")
	mustExec(t, ctx, s, "UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=0 WHERE grade=1")
	mission := func(code, key string, price int) crafting.StartInput {
		return crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_"+code), ExpectedPrice: price, RequestID: key}
	}
	craft := func(recipe, key string) crafting.StartInput {
		return crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: craftID(t, s, ctx, "recipe", recipe), ItemTemplateID: craftID(t, s, ctx, "item", "craft_"+recipe+"_sith_warrior"), RequestID: key}
	}
	start := func(in crafting.StartInput) {
		t.Helper()
		if _, err := r.Start(ctx, a, in); err != nil {
			t.Fatalf("start %s: %v", in.RequestID, err)
		}
	}
	finish := func() {
		t.Helper()
		craftDue(t, s, ctx)
		if ok, err := r.DeliverOne(ctx); err != nil || !ok {
			t.Fatal("delivery", ok, err)
		}
	}
	start(mission("rubat", "old-primary", 5))
	seed, err := os.ReadFile(filepath.Join("..", "..", "seeds", secondWeaponSeed))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, string(seed))
	finish() // A job bought before the update still delivers normally.
	if _, err = r.Start(ctx, a, mission("marilite", "not-skilled", 15)); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatal("mission at support skill 1", err)
	}
	start(mission("fire_node", "old-secondary", 5))
	finish()
	train := crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", "artifice_grade2_trainer"), ExpectedPrice: 15, RequestID: "train-advanced"}
	if _, err = r.Train(ctx, a, train); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatal("recipe at manufacturing skill 1", err)
	}
	browse, err := r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(browse.Missions) != 4 {
		t.Fatalf("expected both grades of both learned support skills, got %d", len(browse.Missions))
	}
	mustExec(t, ctx, s, "UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=10000 WHERE grade=2")
	start(mission("nextor", "early-mission", 15))
	finish()
	var early bool
	if err = s.pool.QueryRow(ctx, "SELECT eligible_for_discovery FROM craft_jobs WHERE request_id='early-mission'").Scan(&early); err != nil || early {
		t.Fatal("discovery below required production skill", early, err)
	}
	start(craft("artifice_trainer", "first-blue"))
	finish()
	if _, err = r.Train(ctx, a, train); err != nil {
		t.Fatal("trainer after first craft", err)
	}
	start(mission("nextor", "new-primary", 15))
	finish()
	start(mission("marilite", "new-secondary", 15))
	finish()
	start(craft("artifice_grade2_trainer", "second-blue"))
	finish()
	start(mission("nextor", "more-primary", 15))
	finish()
	start(mission("marilite", "more-secondary", 15))
	finish()

	// All new materials are on hand. Missing the single old gemstone must leave them intact.
	mustExec(t, ctx, s, `UPDATE character_materials SET quantity=0 WHERE character_id=1 AND material_id=(SELECT id FROM craft_materials WHERE code='fire_node')`)
	purple := craft("artifice_grade2_discovery", "second-purple")
	if _, err = r.Start(ctx, a, purple); !errors.Is(err, crafting.ErrMaterials) {
		t.Fatal("missing earlier gemstone", err)
	}
	mustExec(t, ctx, s, `UPDATE character_materials SET quantity=1 WHERE character_id=1 AND material_id=(SELECT id FROM craft_materials WHERE code='fire_node')`)
	start(purple)
	finish()
	mustExec(t, ctx, s, string(seed))
	balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
	var primary, secondary, old, discoveries, yield int
	err = s.pool.QueryRow(ctx, `SELECT
 (SELECT quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE c.character_id=1 AND m.code='nextor'),
 (SELECT quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE c.character_id=1 AND m.code='marilite'),
 (SELECT quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE c.character_id=1 AND m.code='fire_node'),
 (SELECT count(*) FROM craft_jobs WHERE character_id=1 AND discovered_recipe_id IS NOT NULL),
 (SELECT min_yield FROM craft_missions WHERE code='collect_nextor')`).Scan(&primary, &secondary, &old, &discoveries, &yield)
	if err != nil || balance != 2 || primary != 3 || secondary != 2 || old != 0 || discoveries != 1 || yield != 4 {
		t.Fatal("after upgrade and reseed", balance, primary, secondary, old, discoveries, yield, err)
	}

	var id int64
	if err = s.pool.QueryRow(ctx, "SELECT id FROM character_items WHERE character_id=1 AND item_template_id=$1", purple.ItemTemplateID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	view, err := gear.View(ctx, a, 1)
	if err != nil {
		t.Fatal(err)
	}
	change := equipment.Change{CharacterID: 1, Slot: "main_hand", ItemID: &id, ExpectedRevision: view.Revision}
	if _, err = gear.Change(ctx, a, change); !errors.Is(err, equipment.ErrLevelRequired) {
		t.Fatal("early equip", err)
	}
	mustExec(t, ctx, s, "UPDATE characters SET level=15 WHERE id=1")
	if _, err = gear.Change(ctx, a, change); err != nil {
		t.Fatal("equip at level 15", err)
	}
}
