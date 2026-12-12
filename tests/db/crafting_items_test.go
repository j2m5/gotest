package db_test

import (
	"errors"
	"testing"

	"gotest/internal/crafting"
	"gotest/internal/db"
)

func TestCraftingAllProfessionsMakeAndDiscoverEquipment(t *testing.T) {
	cases := []struct{ prof, first, second, slot string }{{"armstech", "scavenging", "investigation", "main_hand"}, {"artifice", "archaeology", "treasure_hunting", "main_hand"}, {"armormech", "scavenging", "underworld_trading", "chest"}, {"synthweaving", "archaeology", "underworld_trading", "chest"}, {"cybertech", "scavenging", "slicing", "ear"}, {"biochem", "bioanalysis", "diplomacy", "implant"}}
	for _, tc := range cases {
		t.Run(tc.prof, func(t *testing.T) {
			s, ctx, a, _ := merchantFixture(t, 48)
			r := db.NewCraftingRepository(s.pool)
			for _, p := range []string{tc.prof, tc.first, tc.second} {
				craftLearn(t, r, s, ctx, a, "profession", p)
			}
			craftLearn(t, r, s, ctx, a, "recipe", tc.prof+"_trainer")
			mustExec(t, ctx, s, "UPDATE craft_missions SET min_yield=4,max_yield=4,discovery_bp=10000")
			for pass := range 2 {
				for _, p := range []string{tc.first, tc.second} {
					var mid int
					if err := s.pool.QueryRow(ctx, `SELECT m.id FROM craft_missions m JOIN craft_materials s ON s.id=m.material_id JOIN craft_professions p ON p.id=s.profession_id WHERE p.code=$1 AND m.grade=1`, p).Scan(&mid); err != nil {
						t.Fatal(err)
					}
					key := p
					if pass == 1 {
						key += "-again"
					}
					_, err := r.Start(ctx, a, crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: mid, ExpectedPrice: 5, RequestID: key})
					if err != nil {
						t.Fatal(err)
					}
					craftDue(t, s, ctx)
					done, err := r.DeliverOne(ctx)
					if err != nil || !done {
						t.Fatal(done, err)
					}
				}
			}
			for _, tier := range []string{"trainer", "discovery"} {
				rid := craftID(t, s, ctx, "recipe", tc.prof+"_"+tier)
				var template int
				if err := s.pool.QueryRow(ctx, `SELECT o.item_template_id FROM craft_recipe_outputs o JOIN item_templates t ON t.id=o.item_template_id
 WHERE o.recipe_id=$1 AND t.slot=$2 AND t.quality=$3 ORDER BY o.item_template_id LIMIT 1`, rid, tc.slot, map[string]string{"trainer": "prototype", "discovery": "artifact"}[tier]).Scan(&template); err != nil {
					t.Fatal(err)
				}
				in := crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: rid, ItemTemplateID: template, RequestID: tier}
				got, err := r.Start(ctx, a, in)
				if err != nil {
					t.Fatal(err)
				}
				craftDue(t, s, ctx)
				results := make(chan bool, 2)
				errs := make(chan error, 2)
				for range 2 {
					go func() { v, e := db.NewCraftingRepository(s.pool).DeliverOne(ctx); results <- v; errs <- e }()
				}
				delivered := 0
				for range 2 {
					if <-results {
						delivered++
					}
					if e := <-errs; e != nil {
						t.Fatal(e)
					}
				}
				if delivered != 1 {
					t.Fatalf("deliveries %d", delivered)
				}
				replay, err := r.Start(ctx, a, in)
				if err != nil || !replay.Replayed || replay.JobID != got.JobID {
					t.Fatalf("replayed %v %v", replay, err)
				}
			}
			var items, discoveries, attempts int
			err := s.pool.QueryRow(ctx, `SELECT count(item_id),count(discovered_recipe_id),count(*) FILTER (WHERE eligible_for_discovery) FROM craft_jobs WHERE completed_at IS NOT NULL`).Scan(&items, &discoveries, &attempts)
			if err != nil || items != 2 || discoveries != 1 || attempts != 1 {
				t.Fatalf("items/discoveries/attempts %d/%d/%d %v", items, discoveries, attempts, err)
			}
		})
	}
}
func TestCraftingIncompleteRecipeRestoresOtherMaterials(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 30)
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "artifice")
	craftLearn(t, r, s, ctx, a, "recipe", "artifice_trainer")
	mustExec(t, ctx, s, `INSERT INTO character_materials(character_id,material_id,quantity) SELECT 1,id,4 FROM craft_materials WHERE code='rubat'`)
	in := crafting.StartInput{CharacterID: 1, Kind: "craft", TargetID: craftID(t, s, ctx, "recipe", "artifice_trainer"), ItemTemplateID: craftID(t, s, ctx, "item", "craft_artifice_trainer_sith_warrior"), RequestID: "missing"}
	if _, err := r.Start(ctx, a, in); !errors.Is(err, crafting.ErrMaterials) {
		t.Fatalf("missing ingredient: %v", err)
	}
	var q, jobs int
	err := s.pool.QueryRow(ctx, `SELECT (SELECT sum(quantity) FROM character_materials),(SELECT count(*) FROM craft_jobs)`).Scan(&q, &jobs)
	if err != nil || q != 4 || jobs != 0 {
		t.Fatalf("remaining, jobs %d %d %v", q, jobs, err)
	}
	other := in
	other.ItemTemplateID = craftID(t, s, ctx, "item", "craft_artifice_discovery_sith_warrior")
	if _, err = r.Start(ctx, a, other); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatalf("wrong output: %v", err)
	}
}
func TestCraftingDiscoveryBoundary(t *testing.T) {
	for roll := range 10000 {
		if crafting.Discovered(500, roll) != (roll < 500) {
			t.Fatalf("unexpected outcome at %d", roll)
		}
	}
}
