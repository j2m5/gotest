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

const gradeThreeSeed = "67_crafting_grade_three.sql"

func TestCraftingGradeThreeMissions(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var missions, professions, materials int
	err := s.pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT m.profession_id), count(DISTINCT m.id)
 FROM craft_missions j JOIN craft_materials m ON m.id=j.material_id
 WHERE (j.grade,m.grade,j.min_skill,j.price_credits,j.duration_seconds,j.min_yield,j.max_yield,j.discovery_bp)=(3,3,3,25,120,2,4,500)
 AND m.source_url LIKE 'https://%'`).Scan(&missions, &professions, &materials)
	if err != nil || missions != 8 || professions != 8 || materials != 8 {
		t.Fatalf("grade 3 gives %d missions for %d support skills and %d materials: %v", missions, professions, materials, err)
	}
}

func TestCraftingGradeThreeClassEquipment(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var recipeCount, models, names int
	err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT r.id),count(*),count(DISTINCT t.name)
 FROM craft_recipes r LEFT JOIN craft_recipe_outputs o ON o.recipe_id=r.id
 LEFT JOIN item_templates t ON t.id=o.item_template_id WHERE r.grade=3`).Scan(&recipeCount, &models, &names)
	if err != nil || recipeCount != 12 || models != 64 || names != 64 {
		t.Fatalf("%d recipes, %d models, %d names: %v", recipeCount, models, names, err)
	}

	for _, tc := range []struct {
		slot, source                                                          string
		level, seconds, mastery, endurance, power, armor, damage, tech, icons int
	}{
		{"main_hand", "trainer", 25, 210, 0, 0, 0, 0, 19, 38, 8},
		{"main_hand", "discovery", 25, 240, 0, 0, 0, 0, 20, 40, 8},
		{"chest", "trainer", 30, 240, 12, 16, 3, 45, 0, 0, 8},
		{"chest", "discovery", 30, 270, 12, 17, 4, 45, 0, 0, 8},
		{"ear", "trainer", 30, 240, 4, 0, 5, 0, 0, 0, 1},
		{"ear", "discovery", 30, 270, 5, 1, 5, 0, 0, 0, 1},
		{"implant", "trainer", 30, 240, 5, 4, 0, 0, 0, 0, 1},
		{"implant", "discovery", 30, 270, 5, 5, 0, 0, 0, 0, 1},
	} {
		var classes, icons int
		err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT c.id),count(DISTINCT t.icon)
 FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
 JOIN craft_recipe_outputs o ON o.recipe_id=r.id JOIN item_templates t ON t.id=o.item_template_id
 JOIN classes c ON c.id=t.class_id
 JOIN item_templates model ON model.class_id=t.class_id AND model.slot=t.slot AND model.icon=t.icon
   AND model.code=CASE t.slot WHEN 'main_hand' THEN c.code||'_trophy_weapon_20'
       WHEN 'chest' THEN c.code||'_trophy_chest_35' ELSE 'craft_'||p.code||'_'||r.source||'_'||c.code END
   AND (model.source_url,model.source_id)=(t.source_url,t.source_id)
 WHERE r.grade=3 AND r.min_skill=3 AND t.code='craft_'||r.code||'_'||c.code
 AND t.slot=$1 AND r.source=$2 AND t.required_level=$3 AND r.duration_seconds=$4
 AND (t.mastery,t.endurance,t.power,t.armor_rating,t.weapon_damage,t.force_tech_power)=($5,$6,$7,$8,$9,$10)
 AND t.quality=CASE r.source WHEN 'trainer' THEN 'prototype' ELSE 'artifact' END
 AND r.price_credits=CASE r.source WHEN 'trainer' THEN 25 ELSE 0 END
 AND p.code=CASE WHEN t.slot='implant' THEN 'biochem' WHEN t.slot='ear' THEN 'cybertech'
   WHEN c.code IN ('sith_warrior','jedi_knight','sith_inquisitor','jedi_consular')
     THEN CASE t.slot WHEN 'main_hand' THEN 'artifice' ELSE 'synthweaving' END
   ELSE CASE t.slot WHEN 'main_hand' THEN 'armstech' ELSE 'armormech' END END`,
			tc.slot, tc.source, tc.level, tc.seconds, tc.mastery, tc.endurance, tc.power, tc.armor, tc.damage, tc.tech).Scan(&classes, &icons)
		if err != nil || classes != 8 || icons != tc.icons {
			t.Errorf("%s %s: %d classes, %d icons: %v", tc.slot, tc.source, classes, icons, err)
		}
	}
}

func TestCraftingGradeThreeAfterTwoStarterCrafts(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "66_crafting_grade_two_accessories.sql")
	a := repositoryActor(t, ctx, s, 1, "craft-third-upgrade")
	mustExec(t, ctx, s, "UPDATE users SET character_id=1 WHERE id=1")
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, 160, "craft-credits")); err != nil {
		t.Fatal(err)
	}
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"artifice", "archaeology", "treasure_hunting"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	craftLearn(t, r, s, ctx, a, "recipe", "artifice_trainer")
	mustExec(t, ctx, s, "UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=0")
	gather := func(code, key string, price int) crafting.StartInput {
		return crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_"+code), ExpectedPrice: price, RequestID: key}
	}
	craft := func(recipe, key string) crafting.StartInput {
		return crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: craftID(t, s, ctx, "recipe", recipe), ItemTemplateID: craftID(t, s, ctx, "item", "craft_"+recipe+"_sith_warrior"), RequestID: key}
	}
	finish := func(in crafting.StartInput) {
		t.Helper()
		if _, err := r.Start(ctx, a, in); err != nil {
			t.Fatalf("%s: %v", in.RequestID, err)
		}
		craftDue(t, s, ctx)
		if ok, err := r.DeliverOne(ctx); err != nil || !ok {
			t.Fatal("delivery", ok, err)
		}
	}
	finish(gather("rubat", "first", 5))
	finish(gather("fire_node", "second", 5))
	finish(craft("artifice_trainer", "first-item"))
	old := gather("marilite", "pre-upgrade", 15)
	paid, err := r.Start(ctx, a, old)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := os.ReadFile(filepath.Join("..", "..", "seeds", gradeThreeSeed))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, string(seed))
	if again, err := r.Start(ctx, a, old); err != nil || !again.Replayed || again.JobID != paid.JobID {
		t.Fatal("previous paid mission", again, err)
	}
	craftDue(t, s, ctx)
	if ok, err := r.DeliverOne(ctx); err != nil || !ok {
		t.Fatal(ok, err)
	}
	train := crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", "artifice_grade3_trainer"), ExpectedPrice: 25, RequestID: "third-recipe"}
	if _, err := r.Train(ctx, a, train); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatal("production skill 2", err)
	}
	if _, err := r.Start(ctx, a, gather("opila", "locked", 25)); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatal("support skill 2", err)
	}
	mustExec(t, ctx, s, "UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=10000 WHERE grade=3")
	finish(gather("tatooine_flamegem", "early", 25))
	finish(craft("artifice_trainer", "second-item"))
	if _, err := r.Train(ctx, a, train); err != nil {
		t.Fatal("train directly after two starter items", err)
	}
	gem := craftID(t, s, ctx, "mission", "collect_tatooine_flamegem")
	v, err := r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertCraftDiscovery(t, v, gem, 1, 10000)
	finish(gather("rubat", "unlock-archaeology", 5))
	finish(gather("opila", "collect-ore", 25))
	blue := craft("artifice_grade3_trainer", "third-item")
	if _, err := r.Start(ctx, a, blue); !errors.Is(err, crafting.ErrMaterials) {
		t.Fatal("missing grade 2 crystal", err)
	}
	finish(gather("nextor", "obtain-old-crystal", 15))
	finish(blue)
	mustExec(t, ctx, s, string(seed))
	v, err = r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertCraftDiscovery(t, v, gem, 0, 0)
	if len(v.Missions) != 6 {
		t.Fatalf("expected three grades from both support skills, got %d missions", len(v.Missions))
	}
	if v.Credits != 22 {
		t.Fatalf("remaining credits %d", v.Credits)
	}
	var id int64
	err = s.pool.QueryRow(ctx, `SELECT i.id FROM character_items i
 JOIN character_recipes c ON c.character_id=i.character_id JOIN craft_recipes r ON r.id=c.recipe_id
 WHERE i.character_id=1 AND i.item_template_id=$1 AND r.code='artifice_grade3_discovery'`, blue.ItemTemplateID).Scan(&id)
	if err != nil {
		t.Fatal("missing item or discovery", err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	view, err := gear.View(ctx, a, 1)
	if err != nil {
		t.Fatal(err)
	}
	change := equipment.Change{CharacterID: 1, Slot: "main_hand", ItemID: &id, ExpectedRevision: view.Revision}
	mustExec(t, ctx, s, "UPDATE characters SET level=24 WHERE id=1")
	if _, err = gear.Change(ctx, a, change); !errors.Is(err, equipment.ErrLevelRequired) {
		t.Fatal("equip too early", err)
	}
	mustExec(t, ctx, s, "UPDATE characters SET level=25 WHERE id=1")
	if _, err = gear.Change(ctx, a, change); err != nil {
		t.Fatal(err)
	}
}

func TestCraftingGradeThreeBothQualitiesFromTwoSupportSkills(t *testing.T) {
	for _, tc := range []struct {
		profession, primary, secondary, old, main, extra, class, slot string
		level                                                         int
	}{
		{"artifice", "archaeology", "treasure_hunting", "nextor", "opila", "tatooine_flamegem", "sith_warrior", "main_hand", 25},
		{"armstech", "scavenging", "investigation", "bronzium", "phobium", "ceraglass", "bounty_hunter", "main_hand", 25},
		{"armormech", "scavenging", "underworld_trading", "bronzium", "phobium", "xonolite", "bounty_hunter", "chest", 30},
		{"synthweaving", "archaeology", "underworld_trading", "nextor", "opila", "xonolite", "sith_warrior", "chest", 30},
		{"cybertech", "scavenging", "slicing", "bronzium", "phobium", "power_capacitor", "sith_warrior", "ear", 30},
		{"biochem", "bioanalysis", "diplomacy", "genetic_anomaly", "bio_energy_cell", "bioelectric_toxin", "sith_warrior", "implant_1", 30},
	} {
		t.Run(tc.profession, func(t *testing.T) {
			s, ctx, a, _ := merchantFixture(t, 205)
			mustExec(t, ctx, s, `UPDATE characters SET class_id=(SELECT id FROM classes WHERE code=$1),level=$2 WHERE id=1`, tc.class, tc.level)
			r := db.NewCraftingRepository(s.pool)
			for _, p := range []string{tc.profession, tc.primary, tc.secondary} {
				craftLearn(t, r, s, ctx, a, "profession", p)
			}
			mustExec(t, ctx, s, "UPDATE character_professions SET skill=3 WHERE character_id=1")
			mustExec(t, ctx, s, `UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=CASE WHEN code=$1 THEN 10000 ELSE 0 END`, "collect_"+tc.extra)
			trainer := tc.profession + "_grade3_trainer"
			if _, err := r.Train(ctx, a, crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", trainer), ExpectedPrice: 25, RequestID: "train"}); err != nil {
				t.Fatal(err)
			}
			finish := func(in crafting.StartInput) {
				t.Helper()
				if _, err := r.Start(ctx, a, in); err != nil {
					t.Fatal(in.RequestID, err)
				}
				craftDue(t, s, ctx)
				if ok, err := r.DeliverOne(ctx); err != nil || !ok {
					t.Fatal(ok, err)
				}
			}
			gather := func(code, key string, price int) {
				t.Helper()
				finish(crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_"+code), ExpectedPrice: price, RequestID: key})
			}
			makeItem := func(recipe string) {
				t.Helper()
				template := craftID(t, s, ctx, "item", "craft_"+recipe+"_"+tc.class)
				finish(crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: craftID(t, s, ctx, "recipe", recipe), ItemTemplateID: template, RequestID: recipe})
				var id int64
				if err := s.pool.QueryRow(ctx, `SELECT id FROM character_items WHERE character_id=1 AND item_template_id=$1`, template).Scan(&id); err != nil {
					t.Fatal(err)
				}
				gear := db.NewEquipmentRepository(s.pool)
				v, err := gear.View(ctx, a, 1)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = gear.Change(ctx, a, equipment.Change{CharacterID: 1, Slot: tc.slot, ItemID: &id, ExpectedRevision: v.Revision}); err != nil {
					t.Fatal(err)
				}
			}
			checkStock := func(main, extra, old int) {
				t.Helper()
				var got [3]int
				if err := s.pool.QueryRow(ctx, `SELECT sum(c.quantity) FILTER (WHERE m.code=$1),sum(c.quantity) FILTER (WHERE m.code=$2),sum(c.quantity) FILTER (WHERE m.code=$3)
 FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE c.character_id=1`, tc.main, tc.extra, tc.old).Scan(&got[0], &got[1], &got[2]); err != nil || got != [3]int{main, extra, old} {
					t.Fatalf("stock %v after crafting, want %d/%d/%d: %v", got, main, extra, old, err)
				}
			}
			gather(tc.old, "previous", 15)
			gather(tc.main, "main", 25)
			gather(tc.extra, "extra", 25)
			makeItem(trainer)
			checkStock(0, 1, 3)
			gather(tc.main, "more-main", 25)
			gather(tc.main, "last-main", 25)
			gather(tc.extra, "more-extra", 25)
			gather(tc.extra, "last-extra", 25)
			makeItem(tc.profession + "_grade3_discovery")
			checkStock(0, 3, 2)
			if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 0 {
				t.Fatal("unexpected credits after training and missions", balance)
			}
		})
	}
}
