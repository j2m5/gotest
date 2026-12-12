package db_test

import (
	"errors"
	"testing"

	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/wallet"
)

func TestCraftingEndgameItemsUnavailableEvenWithCatalogMistake(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 100)
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"synthweaving", "archaeology"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	mustExec(t, ctx, s, "UPDATE character_professions SET skill=5 WHERE character_id=1")
	mixed := craftID(t, s, ctx, "recipe", "synthweaving_grade5_trainer")
	if _, err := r.Train(ctx, a, crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: mixed, ExpectedPrice: 45, RequestID: "learn-grade-five"}); err != nil {
		t.Fatal(err)
	}

	// Keep three valid class variants in the learned recipe. Simulate an entire
	// trainer recipe and a discovery recipe accidentally linked to endgame gear.
	mustExec(t, ctx, s, `UPDATE characters SET level=50 WHERE id=1;
 INSERT INTO character_materials(character_id,material_id,quantity) SELECT 1,id,10 FROM craft_materials;
 UPDATE item_templates SET required_level=50
 WHERE code='craft_synthweaving_grade5_trainer_sith_warrior' OR id IN (
    SELECT o.item_template_id FROM craft_recipe_outputs o JOIN craft_recipes r ON r.id=o.recipe_id
    WHERE r.code IN ('synthweaving_grade2_trainer','synthweaving_discovery'))`)
	v, err := r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	blocked := craftID(t, s, ctx, "recipe", "synthweaving_grade2_trainer")
	allowed := 0
	for _, recipe := range v.Recipes {
		if recipe.ID == blocked {
			t.Error("trainer offers a recipe without craftable outputs")
		}
		if recipe.ID == mixed {
			allowed = len(recipe.Outputs)
		}
		for _, it := range recipe.Outputs {
			if it.RequiredLevel >= 50 {
				t.Error("endgame item in workshop", it.Code)
			}
		}
	}
	if allowed != 3 {
		t.Errorf("craftable variants: got %d, want 3", allowed)
	}
	assertCraftDiscovery(t, v, craftID(t, s, ctx, "mission", "collect_rubat"), 0, 0)
	if _, err = r.Train(ctx, a, crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: blocked, ExpectedPrice: 15, RequestID: "endgame-recipe"}); !errors.Is(err, crafting.ErrUnavailable) {
		t.Error("endgame recipe training", err)
	}
	in := crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: mixed, ItemTemplateID: craftID(t, s, ctx, "item", "craft_synthweaving_grade5_trainer_sith_warrior"), RequestID: "endgame-item"}
	if _, err = r.Start(ctx, a, in); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatal("endgame item crafting", err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 45 {
		t.Fatal("failed training charged credits", balance)
	}
	var used int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM character_materials WHERE character_id=1 AND quantity<>10`).Scan(&used); err != nil || used != 0 {
		t.Fatal("failed craft consumed materials", used, err)
	}
	// The limit concerns the item's required level, never the character's.
	in.ItemTemplateID = craftID(t, s, ctx, "item", "craft_synthweaving_grade5_trainer_jedi_knight")
	if _, err = r.Start(ctx, a, in); err != nil {
		t.Fatal("level 50 player should still be able to craft level 49 gear", err)
	}
}
