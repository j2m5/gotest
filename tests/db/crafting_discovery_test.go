package db_test

import (
	"strconv"
	"testing"

	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/wallet"
)

func TestCraftingDiscoveryChance(t *testing.T) {
	for _, tc := range []struct{ misses, base, attempt, chance int }{
		{0, 500, 1, 500}, {5, 500, 6, 500}, {6, 500, 7, 700}, {7, 500, 8, 900},
		{18, 500, 19, 3100}, {19, 500, 20, 10000}, {45, 500, 20, 10000},
		{6, 125, 7, 325}, {7, 9900, 8, 10000}, {0, 10000, 1, 10000},
	} {
		d := crafting.NextDiscovery(tc.base, tc.misses)
		if d == nil || d.Attempt != tc.attempt || d.GuaranteedAt != 20 || d.ChanceBP != tc.chance {
			t.Errorf("base %d after %d misses: got %+v, want attempt %d with %d bp", tc.base, tc.misses, d, tc.attempt, tc.chance)
		}
	}
	if d := crafting.NextDiscovery(0, 25); d != nil {
		t.Errorf("disabled discovery: %+v", d)
	}
}

func assertCraftDiscovery(t *testing.T, v *crafting.View, id, attempt, chance int) {
	t.Helper()
	for _, m := range v.Missions {
		if m.ID != id {
			continue
		}
		if attempt == 0 && m.Discovery == nil {
			return
		}
		if d := m.Discovery; d == nil || d.Attempt != attempt || d.ChanceBP != chance || d.GuaranteedAt != 20 {
			t.Fatalf("mission %s: got %+v, want attempt %d with %d bp", m.Name, d, attempt, chance)
		}
		return
	}
	t.Fatalf("mission %d missing", id)
}

func TestCraftingDiscoverySharedStreakAndGuarantee(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 150)
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"archaeology", "treasure_hunting"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	rubat := craftID(t, s, ctx, "mission", "collect_rubat")
	fire := craftID(t, s, ctx, "mission", "collect_fire_node")
	nextor := craftID(t, s, ctx, "mission", "collect_nextor")
	view := func() *crafting.View {
		t.Helper()
		v, err := r.View(ctx, a, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	start := func(in crafting.StartInput) *crafting.Result {
		t.Helper()
		res, err := r.Start(ctx, a, in)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	miss := func(id, price int, key string) {
		t.Helper()
		res := start(crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: id, ExpectedPrice: price, RequestID: key})
		// Simulate a known sequence of unsuccessful rolls without changing eligibility.
		mustExec(t, ctx, s, "UPDATE craft_jobs SET discovered_recipe_id=NULL WHERE id=$1", res.JobID)
		craftDue(t, s, ctx)
	}
	assertCraftDiscovery(t, view(), rubat, 0, 0)
	miss(rubat, 5, "no-production")
	craftLearn(t, r, s, ctx, a, "profession", "artifice")
	v := view()
	assertCraftDiscovery(t, v, rubat, 1, 500)
	assertCraftDiscovery(t, v, nextor, 0, 0)
	miss(nextor, 15, "low-production-skill")
	for i := range 6 {
		miss([]int{rubat, fire}[i%2], 5, "one-"+strconv.Itoa(i))
	}
	v = view()
	assertCraftDiscovery(t, v, rubat, 7, 700)
	assertCraftDiscovery(t, v, fire, 7, 700)
	mustExec(t, ctx, s, "UPDATE character_professions SET skill=2 WHERE production AND character_id=1")
	assertCraftDiscovery(t, view(), nextor, 1, 500)
	miss(nextor, 15, "two")
	for i := 6; i < 19; i++ {
		miss(rubat, 5, "one-"+strconv.Itoa(i))
	}
	// Completion of attempt 19 is picked up by Start, without fetching a history page.
	last := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: fire, ExpectedPrice: 5, RequestID: "guarantee"}
	paid := start(last)
	if retry := start(last); !retry.Replayed || retry.JobID != paid.JobID {
		t.Fatal("duplicate start", retry)
	}
	v = view()
	if v.Active == nil || v.Active.Discovery != "" || v.Active.Quantity != 0 {
		t.Fatal("active reward exposed", v.Active)
	}
	assertCraftDiscovery(t, v, fire, 0, 0)
	// The catalog can change while an already rolled reward is waiting.
	mustExec(t, ctx, s, "UPDATE craft_missions SET discovery_bp=0 WHERE id=$1", fire)
	craftDue(t, s, ctx)
	if ok, err := r.DeliverOne(ctx); err != nil || !ok {
		t.Fatal("offline completion", ok, err)
	}
	if retry := start(last); !retry.Replayed || retry.JobID != paid.JobID {
		t.Fatal("replayed after delivery", retry)
	}
	v = view()
	if v.Recent[0].ID != paid.JobID || v.Recent[0].Discovery == "" || v.Recent[0].Quantity < 2 || v.Recent[0].Quantity > 4 {
		t.Fatal("guaranteed reward and material", v.Recent[0])
	}
	assertCraftDiscovery(t, v, rubat, 0, 0)
	assertCraftDiscovery(t, v, nextor, 2, 500)
	if got, _ := walletState(t, ctx, s, 1, wallet.Credits); got != 0 {
		t.Fatalf("balance %d", got)
	}
	var learned int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM character_recipes c JOIN craft_recipes r ON r.id=c.recipe_id
 WHERE c.character_id=1 AND r.code='artifice_discovery'`).Scan(&learned); err != nil || learned != 1 {
		t.Fatal("learned once", learned, err)
	}
	// A later catalog addition starts a new streak after the previous discovery.
	mustExec(t, ctx, s, `INSERT INTO craft_recipes(code,name,profession_id,source,grade,min_skill,price_credits,duration_seconds)
 SELECT 'additional_discovery',name,profession_id,source,grade,min_skill,price_credits,duration_seconds FROM craft_recipes WHERE code='artifice_discovery';
 INSERT INTO craft_recipe_outputs(recipe_id,item_template_id)
 SELECT r.id,t.id FROM craft_recipes r CROSS JOIN item_templates t
 WHERE r.code='additional_discovery' AND t.code='craft_artifice_discovery_sith_warrior'`)
	v = view()
	assertCraftDiscovery(t, v, rubat, 1, 500)
	assertCraftDiscovery(t, v, fire, 0, 0)
}

func TestCraftingDiscoveryPreexistingGradeTwoMisses(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 325)
	const indexMigration = "20261212000100_crafting_discovery_history"
	executeMigration(t, ctx, s, indexMigration+".down.sql")
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"artifice", "archaeology"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	mustExec(t, ctx, s, `UPDATE character_professions SET skill=2 WHERE character_id=1;
 INSERT INTO character_professions(character_id,profession_id,slot,skill)
 SELECT 2,profession_id,slot,skill FROM character_professions WHERE character_id=1`)
	mission := craftID(t, s, ctx, "mission", "collect_nextor")
	in := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: mission, ExpectedPrice: 15}
	for i := range 20 {
		in.RequestID = "old-" + strconv.Itoa(i)
		res, err := r.Start(ctx, a, in)
		if err != nil {
			t.Fatal(err)
		}
		// Model the old flat chance, including a paid twentieth mission still in flight.
		mustExec(t, ctx, s, "UPDATE craft_jobs SET discovered_recipe_id=NULL WHERE id=$1", res.JobID)
		if i < 19 {
			craftDue(t, s, ctx)
		}
	}
	executeMigration(t, ctx, s, indexMigration+".up.sql")
	if replay, err := r.Start(ctx, a, in); err != nil || !replay.Replayed {
		t.Fatal(replay, err)
	}
	craftDue(t, s, ctx)
	v, err := r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.Recent[0].Discovery != "" || v.NextBefore == 0 {
		t.Fatal("altered existing job or missing history")
	}
	assertCraftDiscovery(t, v, mission, 20, 10000)
	assertCraftDiscovery(t, v, craftID(t, s, ctx, "mission", "collect_rubat"), 1, 500)
	mustExec(t, ctx, s, "UPDATE users SET character_id=2 WHERE id=1")
	other, err := r.View(ctx, a, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertCraftDiscovery(t, other, mission, 1, 500)
	mustExec(t, ctx, s, "UPDATE users SET character_id=1 WHERE id=1")
	in.RequestID = "after-update"
	if _, err = r.Start(ctx, a, in); err != nil {
		t.Fatal(err)
	}
	craftDue(t, s, ctx)
	v, err = r.View(ctx, a, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if v.Recent[0].Discovery == "" {
		t.Fatal("new mission missed the guaranteed grade two recipe")
	}
	assertCraftDiscovery(t, v, mission, 0, 0)
}
