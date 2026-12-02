package db_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"

	"gotest/internal/character"
	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/wallet"
)

func craftID(t *testing.T, s *testStorage, ctx context.Context, kind, code string) int {
	t.Helper()
	tables := map[string]string{"profession": "craft_professions", "recipe": "craft_recipes", "mission": "craft_missions", "item": "item_templates"}
	var id int
	if err := s.pool.QueryRow(ctx, "SELECT id FROM "+tables[kind]+" WHERE code=$1", code).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
func craftLearn(t *testing.T, r *db.CraftingRepository, s *testStorage, ctx context.Context, a character.Actor, kind, code string) {
	t.Helper()
	price := 5
	if kind == "recipe" {
		price = 3
	}
	in := crafting.TrainInput{CharacterID: 1, Kind: kind, TargetID: craftID(t, s, ctx, kind, code), ExpectedPrice: price, RequestID: "learn-" + code}
	if _, err := r.Train(ctx, a, in); err != nil {
		t.Fatalf("train %s: %v", code, err)
	}
}
func craftDue(t *testing.T, s *testStorage, ctx context.Context) {
	t.Helper()
	mustExec(t, ctx, s, `UPDATE craft_jobs SET started_at=started_at-interval '2 hours',finishes_at=finishes_at-interval '2 hours' WHERE completed_at IS NULL`)
}
func TestCraftingHistoryKeepsEveryCompletionAndCurrentWork(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 70)
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "scavenging")
	in := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_desh"), ExpectedPrice: 5}
	var ids []int64
	for i := range 12 {
		in.RequestID = "history-" + strconv.Itoa(i)
		res, err := r.Start(ctx, a, in)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, res.JobID)
		if i < 11 {
			craftDue(t, s, ctx)
		}
	}
	first, err := r.View(ctx, a, 1, 0)
	if err != nil || len(first.Recent) != 10 || first.NextBefore != ids[1] || first.Active == nil || first.Active.ID != ids[11] {
		t.Fatalf("first page %+v, %v", first, err)
	}
	last, err := r.View(ctx, a, 1, first.NextBefore)
	if err != nil || len(last.Recent) != 1 || last.Recent[0].ID != ids[0] || last.Recent[0].Quantity < 2 || last.NextBefore != 0 || last.Active == nil || last.Active.Quantity != 0 {
		t.Fatalf("older results %+v, %v", last, err)
	}
}
func TestCraftingMissionChargesExactlyFiveOnce(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 9)
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "scavenging")
	in := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_desh"), ExpectedPrice: 5, RequestID: "salvage"}
	if _, err := r.Start(ctx, a, in); !errors.Is(err, wallet.ErrInsufficientFunds) {
		t.Fatalf("four credits: %v", err)
	}
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, 1, "fifth")); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan *crafting.Result, 2)
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); res, err := r.Start(ctx, a, in); results <- res; errs <- err }()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	repeats := 0
	for result := range results {
		if result.Replayed {
			repeats++
		}
	}
	if repeats != 1 {
		t.Fatalf("replays %d", repeats)
	}
	if got, _ := walletState(t, ctx, s, 1, wallet.Credits); got != 0 {
		t.Fatalf("remaining credits %d", got)
	}
	v, err := r.View(ctx, a, 1, 0)
	if err != nil || v.Active == nil || v.Active.Quantity != 0 || v.Active.Discovery != "" {
		t.Fatalf("active hidden reward: %+v %v", v, err)
	}
	in.RequestID = "second"
	if _, err = r.Start(ctx, a, in); !errors.Is(err, crafting.ErrBusy) {
		t.Fatalf("overlap: %v", err)
	}
	craftDue(t, s, ctx)
	v, err = r.View(ctx, a, 1, 0)
	if err != nil || v.Active != nil || len(v.Recent) != 1 || v.Recent[0].Quantity < 2 || v.Recent[0].Quantity > 4 {
		t.Fatalf("finished mission: %+v %v", v, err)
	}
}
func TestCraftingTrainerLimitsAndConcurrentPurchases(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 50)
	r := db.NewCraftingRepository(s.pool)
	craftLearn(t, r, s, ctx, a, "profession", "artifice")
	craftLearn(t, r, s, ctx, a, "profession", "archaeology")
	input := crafting.TrainInput{CharacterID: 1, Kind: "profession", TargetID: craftID(t, s, ctx, "profession", "treasure_hunting"), ExpectedPrice: 5, RequestID: "last-slot"}
	errs := make(chan error, 2)
	for range 2 {
		go func() { _, err := r.Train(ctx, a, input); errs <- err }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	for _, code := range []string{"armstech", "investigation"} {
		other := input
		other.RequestID = code
		other.TargetID = craftID(t, s, ctx, "profession", code)
		if _, err := r.Train(ctx, a, other); !errors.Is(err, crafting.ErrSlots) {
			t.Fatalf("%s: %v", code, err)
		}
	}
	other := crafting.TrainInput{CharacterID: 1, Kind: "recipe", TargetID: craftID(t, s, ctx, "recipe", "armstech_trainer"), ExpectedPrice: 3, RequestID: "foreign"}
	if _, err := r.Train(ctx, a, other); !errors.Is(err, crafting.ErrUnavailable) {
		t.Fatalf("foreign recipe: %v", err)
	}
	if got, _ := walletState(t, ctx, s, 1, wallet.Credits); got != 35 {
		t.Fatalf("balance %d", got)
	}
	mustExec(t, ctx, s, "UPDATE users SET character_id=2 WHERE id=1")
	if _, err := r.Train(ctx, a, input); !errors.Is(err, character.ErrSelectionChanged) {
		t.Fatalf("stale selection: %v", err)
	}
}

func TestCraftingCompetingProfessionsAndMissionsChargeOneWinner(t *testing.T) {
	s, ctx, a, _ := merchantFixture(t, 40)
	r := db.NewCraftingRepository(s.pool)
	compete := func(first, second func() error, conflict error) {
		t.Helper()
		start, results := make(chan struct{}), make(chan error, 2)
		for _, action := range []func() error{first, second} {
			go func() { <-start; results <- action() }()
		}
		close(start)
		one, two := <-results, <-results
		if !((one == nil && errors.Is(two, conflict)) || (two == nil && errors.Is(one, conflict))) {
			t.Fatalf("concurrent results %v and %v, want one %v", one, two, conflict)
		}
	}
	learn := func(code string) func() error {
		in := crafting.TrainInput{CharacterID: 1, Kind: "profession", TargetID: craftID(t, s, ctx, "profession", code), ExpectedPrice: 5, RequestID: code}
		return func() error { _, err := r.Train(ctx, a, in); return err }
	}
	compete(learn("artifice"), learn("biochem"), crafting.ErrSlots)
	craftLearn(t, r, s, ctx, a, "profession", "archaeology")
	craftLearn(t, r, s, ctx, a, "profession", "scavenging")
	mission := func(code string) func() error {
		in := crafting.StartInput{CharacterID: 1, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", code), ExpectedPrice: 5, RequestID: code}
		return func() error { _, err := r.Start(ctx, a, in); return err }
	}
	compete(mission("collect_rubat"), mission("collect_desh"), crafting.ErrBusy)
	var production, jobs int
	err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_professions WHERE production), (SELECT count(*) FROM craft_jobs)`).Scan(&production, &jobs)
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); err != nil || jobs != 1 || production != 1 || balance != 20 {
		t.Fatal(production, jobs, balance, err)
	}
}
