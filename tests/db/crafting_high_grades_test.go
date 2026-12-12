package db_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/wallet"
)

func TestCraftingHighGradesCatalog(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var top, endgame int
	err := s.pool.QueryRow(ctx, `SELECT max(t.required_level),count(*) FILTER(WHERE t.required_level>=50)
 FROM craft_recipe_outputs o JOIN item_templates t ON t.id=o.item_template_id`).Scan(&top, &endgame)
	if err != nil || top != 49 || endgame != 0 {
		t.Errorf("crafting cap: max %d, endgame items %d, %v", top, endgame, err)
	}
	var duplicates []string
	err = s.pool.QueryRow(ctx, `SELECT ARRAY(SELECT t.name FROM craft_recipe_outputs o
 JOIN item_templates t ON t.id=o.item_template_id
 GROUP BY t.name HAVING count(DISTINCT t.id)>1 AND max(t.required_level)>=35 ORDER BY t.name)`).Scan(&duplicates)
	if err != nil || len(duplicates) != 0 {
		t.Errorf("indistinguishable crafted items: %v, %v", duplicates, err)
	}
	for _, g := range []struct{ grade, price, gather, craft, weapon, other int }{
		{4, 35, 150, 270, 35, 40}, {5, 45, 180, 330, 45, 49},
	} {
		var missions, professions, materials int
		err := s.pool.QueryRow(ctx, `SELECT count(*),count(DISTINCT m.profession_id),count(DISTINCT m.id)
 FROM craft_missions j JOIN craft_materials m ON m.id=j.material_id
 WHERE j.grade=$1 AND j.min_skill=$1 AND j.price_credits=$2 AND j.duration_seconds=$3
 AND (j.min_yield,j.max_yield,j.discovery_bp)=(2,4,500) AND m.source_url LIKE 'https://%'`, g.grade, g.price, g.gather).Scan(&missions, &professions, &materials)
		if err != nil || missions != 8 || professions != 8 || materials != 8 {
			t.Errorf("grade %d: %d missions for %d support skills and %d materials: %v", g.grade, missions, professions, materials, err)
		}
		var recipes, outputs, names, combos int
		err = s.pool.QueryRow(ctx, `SELECT count(DISTINCT r.id),count(*),count(DISTINCT t.name),count(DISTINCT (t.class_id,t.slot,r.source))
 FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
 JOIN craft_recipe_outputs o ON o.recipe_id=r.id JOIN item_templates t ON t.id=o.item_template_id
 JOIN classes c ON c.id=t.class_id
 JOIN item_templates prior ON prior.code='craft_'||p.code||'_grade3_'||r.source||'_'||c.code AND prior.slot=t.slot
 WHERE r.grade=$1 AND r.min_skill=$1 AND t.code='craft_'||r.code||'_'||c.code
 AND r.price_credits=CASE r.source WHEN 'trainer' THEN $2::int ELSE 0 END
 AND r.duration_seconds=$3::int+CASE t.slot WHEN 'main_hand' THEN 0 ELSE 30 END+CASE r.source WHEN 'trainer' THEN 0 ELSE 30 END
 AND t.required_level=CASE t.slot WHEN 'main_hand' THEN $4::int ELSE $5::int END AND t.quality=prior.quality
 AND EXISTS (SELECT FROM item_templates model WHERE model.class_id=t.class_id AND model.slot=t.slot
             AND model.id<>t.id AND model.required_level<=35 AND model.icon=t.icon
             AND (model.source_url,model.source_id)=(t.source_url,t.source_id))`, g.grade, g.price, g.craft, g.weapon, g.other).Scan(&recipes, &outputs, &names, &combos)
		if err != nil || recipes != 12 || outputs != 64 || names != 64 || combos != 64 {
			t.Errorf("grade %d: %d recipes, %d outputs, %d names, %d class/slot/quality variants: %v", g.grade, recipes, outputs, names, combos, err)
		}
	}
}

func TestCraftingHighGradesClassStats(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	for _, tier := range []struct {
		grade, damage, tech, mastery, endurance, power, armor int
		source                                                string
	}{
		{4, 22, 44, 14, 17, 4, 48, "trainer"},
		{4, 23, 46, 15, 18, 4, 48, "discovery"},
		{5, 24, 48, 16, 19, 5, 52, "trainer"},
		{5, 25, 52, 17, 20, 6, 53, "discovery"},
	} {
		var weapons, chests int
		err := s.pool.QueryRow(ctx, `SELECT
 count(DISTINCT t.class_id) FILTER (WHERE t.slot='main_hand' AND (t.weapon_damage,t.force_tech_power)=($3,$4)),
 count(DISTINCT t.class_id) FILTER (WHERE t.slot='chest' AND (t.mastery,t.endurance,t.power,t.armor_rating)=($5,$6,$7,$8))
 FROM craft_recipe_outputs o JOIN craft_recipes r ON r.id=o.recipe_id
 JOIN item_templates t ON t.id=o.item_template_id WHERE r.grade=$1 AND r.source=$2`,
			tier.grade, tier.source, tier.damage, tier.tech, tier.mastery, tier.endurance, tier.power, tier.armor).Scan(&weapons, &chests)
		if err != nil || weapons != 8 || chests != 8 {
			t.Errorf("grade %d %s: %d classes with expected weapon, %d with chest, %v", tier.grade, tier.source, weapons, chests, err)
		}
	}
}

func TestCraftingHighGradesProgression(t *testing.T) {
	for _, tc := range []struct {
		profession, primary, secondary, main2, main3, extra3, main4, extra4, main5, extra5, class, slot string
	}{
		{"artifice", "archaeology", "treasure_hunting", "nextor", "opila", "tatooine_flamegem", "firkrann", "ice_jewel", "damind", "nova_crystal", "sith_warrior", "main_hand"},
		{"armstech", "scavenging", "investigation", "bronzium", "phobium", "ceraglass", "bondite", "laminasteel", "electrum", "plexisteel", "bounty_hunter", "main_hand"},
		{"armormech", "scavenging", "underworld_trading", "bronzium", "phobium", "xonolite", "bondite", "neuranium", "electrum", "quadranium", "bounty_hunter", "chest"},
		{"synthweaving", "archaeology", "underworld_trading", "nextor", "opila", "xonolite", "firkrann", "neuranium", "damind", "quadranium", "sith_warrior", "chest"},
		{"cybertech", "scavenging", "slicing", "bronzium", "phobium", "power_capacitor", "bondite", "sonic_imprint_sensor", "electrum", "energy_converter", "sith_warrior", "ear"},
		{"biochem", "bioanalysis", "diplomacy", "genetic_anomaly", "bio_energy_cell", "bioelectric_toxin", "alien_bacteria", "synthetic_blood", "parasitic_microorganism", "experimental_serum", "sith_warrior", "implant_1"},
	} {
		t.Run(tc.profession, func(t *testing.T) {
			s, ctx, a, _ := merchantFixture(t, 895)
			r := db.NewCraftingRepository(s.pool)
			for _, p := range []string{tc.profession, tc.primary, tc.secondary} {
				craftLearn(t, r, s, ctx, a, "profession", p)
			}
			mustExec(t, ctx, s, `UPDATE characters SET class_id=(SELECT id FROM classes WHERE code=$1) WHERE id=1`, tc.class)
			mustExec(t, ctx, s, `UPDATE character_professions SET skill=3 WHERE character_id=1;
 UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=10000`)
			finish := func(in crafting.StartInput) {
				t.Helper()
				if _, err := r.Start(ctx, a, in); err != nil {
					t.Fatal(in.RequestID, err)
				}
				craftDue(t, s, ctx)
				if ok, err := r.DeliverOne(ctx); err != nil || !ok {
					t.Fatal("delivery", in.RequestID, ok, err)
				}
			}
			mission := func(material string, price, n int) crafting.StartInput {
				return crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_"+material), ExpectedPrice: price, RequestID: fmt.Sprintf("%s-%d", material, n)}
			}
			checkStock := func(material string, want int) {
				t.Helper()
				var got int
				if err := s.pool.QueryRow(ctx, `SELECT c.quantity FROM character_materials c JOIN craft_materials m ON m.id=c.material_id WHERE c.character_id=1 AND m.code=$1`, material).Scan(&got); err != nil || got != want {
					t.Fatal(material, got, want, err)
				}
			}
			for _, g := range []struct {
				grade, price, weapon, other, extraRuns int
				old, main, extra                       string
			}{{4, 35, 35, 40, 3, tc.main3, tc.main4, tc.extra4}, {5, 45, 45, 49, 4, tc.main4, tc.main5, tc.extra5}} {
				key := fmt.Sprintf("%s_grade%d_", tc.profession, g.grade)
				train := crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", key+"trainer"), ExpectedPrice: g.price, RequestID: key + "learn"}
				if g.grade == 4 {
					if _, err := r.Train(ctx, a, train); !errors.Is(err, crafting.ErrUnavailable) {
						t.Fatal("premature training", err)
					}
					if _, err := r.Start(ctx, a, mission(g.main, g.price, 0)); !errors.Is(err, crafting.ErrUnavailable) {
						t.Fatal("premature mission", err)
					}
					// Advance naturally from skill 3, with four units of the previous material left over.
					old := tc.profession + "_grade3_trainer"
					rid := craftID(t, s, ctx, "recipe", old)
					if _, err := r.Train(ctx, a, crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: rid, ExpectedPrice: 25, RequestID: "learn-third"}); err != nil {
						t.Fatal(err)
					}
					finish(mission(tc.main2, 15, 0))
					finish(mission(tc.main3, 25, 0))
					finish(mission(tc.main3, 25, 1))
					finish(mission(tc.extra3, 25, 0))
					finish(crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: rid,
						ItemTemplateID: craftID(t, s, ctx, "item", "craft_"+old+"_"+tc.class), RequestID: old})
					checkStock(tc.main3, 4)
				}
				if _, err := r.Train(ctx, a, train); err != nil {
					t.Fatal("training", key, err)
				}
				v, err := r.View(ctx, a, 1, 0)
				if err != nil {
					t.Fatal(err)
				}
				assertCraftDiscovery(t, v, mission(g.extra, g.price, 0).TargetID, 1, 10000)
				for i := range 5 {
					finish(mission(g.main, g.price, i))
				}
				for i := range g.extraRuns {
					finish(mission(g.extra, g.price, i))
				}
				if g.grade == 4 {
					next := crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", tc.profession+"_grade5_trainer"), ExpectedPrice: 45, RequestID: "locked-five"}
					if _, err := r.Train(ctx, a, next); !errors.Is(err, crafting.ErrUnavailable) {
						t.Fatal("grade 5 at skill 4", err)
					}
				}
				level := g.other
				if tc.slot == "main_hand" {
					level = g.weapon
				}
				for _, source := range []string{"trainer", "discovery"} {
					recipe := key + source
					id := craftID(t, s, ctx, "item", "craft_"+recipe+"_"+tc.class)
					finish(crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: craftID(t, s, ctx, "recipe", recipe), ItemTemplateID: id, RequestID: recipe})
					if source == "trainer" {
						if g.grade == 4 {
							checkStock(g.main, 15)
							checkStock(g.extra, 8)
						} else {
							checkStock(g.main, 14)
							checkStock(g.extra, 11)
						}
					}
					var item int64
					if err := s.pool.QueryRow(ctx, "SELECT id FROM character_items WHERE character_id=1 AND item_template_id=$1", id).Scan(&item); err != nil {
						t.Fatal(err)
					}
					gear := db.NewEquipmentRepository(s.pool)
					worn, err := gear.View(ctx, a, 1)
					if err != nil {
						t.Fatal(err)
					}
					change := equipment.Change{CharacterID: 1, Slot: tc.slot, ItemID: &item, ExpectedRevision: worn.Revision}
					mustExec(t, ctx, s, "UPDATE characters SET level=$1 WHERE id=1", level-1)
					if _, err := gear.Change(ctx, a, change); !errors.Is(err, equipment.ErrLevelRequired) {
						t.Fatal("equipped too early", recipe, err)
					}
					mustExec(t, ctx, s, "UPDATE characters SET level=$1 WHERE id=1", level)
					if _, err := gear.Change(ctx, a, change); err != nil {
						t.Fatal("equip", recipe, err)
					}
				}
				if g.grade == 4 {
					checkStock(g.old, 2)
					checkStock(g.main, 5)
					checkStock(g.extra, 0)
				} else {
					checkStock(g.old, 3)
					checkStock(g.main, 2)
					checkStock(g.extra, 1)
				}
			}
			if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 0 {
				t.Fatal("balance", balance)
			}
		})
	}
}

func TestCraftingHighGradesReseedKeepsLocalTuning(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 42)
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "archaeology")
	seed, err := os.ReadFile(filepath.Join("..", "..", "seeds", "68_crafting_grades_four_five.sql"))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE character_professions SET skill=4 WHERE character_id=1;
 UPDATE craft_missions SET price_credits=37 WHERE code='collect_firkrann';
 UPDATE item_templates SET endurance=93 WHERE code='craft_biochem_grade5_discovery_sith_warrior'`)
	in := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_firkrann"), ExpectedPrice: 37, RequestID: "pre-reseed"}
	paid, err := r.Start(ctx, a, in)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, string(seed))
	if replay, err := r.Start(ctx, a, in); err != nil || !replay.Replayed || replay.JobID != paid.JobID {
		t.Fatal("paid work lost", replay, err)
	}
	craftDue(t, s, ctx)
	if done, err := r.DeliverOne(ctx); err != nil || !done {
		t.Fatal("delivery after reseed", done, err)
	}
	var price, stat, outputs int
	err = s.pool.QueryRow(ctx, `SELECT (SELECT price_credits FROM craft_missions WHERE code='collect_firkrann'),
 (SELECT endurance FROM item_templates WHERE code='craft_biochem_grade5_discovery_sith_warrior'),
 (SELECT count(*) FROM craft_recipe_outputs o JOIN craft_recipes r ON r.id=o.recipe_id WHERE r.grade IN (4,5))`).Scan(&price, &stat, &outputs)
	if err != nil || price != 37 || stat != 93 || outputs != 128 {
		t.Fatal("reseed", price, stat, outputs, err)
	}
}
