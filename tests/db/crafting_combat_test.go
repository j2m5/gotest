package db_test

import (
	"context"
	"errors"
	"testing"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/crafting"
	"gotest/internal/db"
	"gotest/internal/wallet"
)

func preparedMission(t *testing.T, s *testStorage, ctx context.Context, a character.Actor, id int) (*db.CraftingRepository, crafting.StartInput) {
	t.Helper()
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(id, wallet.Credits, 15, "craft-funds")); err != nil {
		t.Fatal(err)
	}
	repo := db.NewCraftingRepository(s.pool)
	_, err := repo.Train(ctx, a, crafting.TrainInput{CharacterID: id, Kind: "profession", TargetID: craftID(t, s, ctx, "profession", "scavenging"), ExpectedPrice: 5, RequestID: "learn"})
	if err != nil {
		t.Fatal(err)
	}
	return repo, crafting.StartInput{CharacterID: id, Kind: "mission", TargetID: craftID(t, s, ctx, "mission", "collect_desh"), ExpectedPrice: 5, RequestID: "salvage"}
}
func TestCraftingBlocksPvEAndReleasesAtExpiry(t *testing.T) {
	s, ctx, a, _, battle := combatFixture(t)
	r, job := preparedMission(t, s, ctx, a, battle.CharacterID)
	if _, err := r.Start(ctx, a, job); err != nil {
		t.Fatal(err)
	}
	fights := db.NewCombatRepository(s.pool)
	if _, err := fights.Start(ctx, a, battle); !errors.Is(err, crafting.ErrBusy) {
		t.Fatalf("combat during work: %v", err)
	}
	craftDue(t, s, ctx)
	if _, err := fights.Start(ctx, a, battle); err != nil {
		t.Fatalf("combat after deadline: %v", err)
	}
	job.RequestID = "while-fighting"
	if _, err := r.Start(ctx, a, job); !errors.Is(err, combat.ErrInBattle) {
		t.Fatalf("job during fight: %v", err)
	}
	var count int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM craft_jobs WHERE completed_at IS NOT NULL").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
func TestCraftingRacesPvE(t *testing.T) {
	s, ctx, a, _, battle := combatFixture(t)
	r, job := preparedMission(t, s, ctx, a, battle.CharacterID)
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; _, err := r.Start(ctx, a, job); results <- err }()
	go func() { <-start; _, err := db.NewCombatRepository(s.pool).Start(ctx, a, battle); results <- err }()
	close(start)
	winners := 0
	for range 2 {
		err := <-results
		if err == nil {
			winners++
		} else if !errors.Is(err, crafting.ErrBusy) && !errors.Is(err, combat.ErrInBattle) {
			t.Fatal(err)
		}
	}
	var jobs, fights int
	if err := s.pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM craft_jobs),(SELECT count(*) FROM battles)").Scan(&jobs, &fights); err != nil || winners != 1 || jobs+fights != 1 {
		t.Fatalf("winners/jobs/battles %d/%d/%d %v", winners, jobs, fights, err)
	}
	balance, _ := walletState(t, ctx, s, battle.CharacterID, wallet.Credits)
	if balance != int64(10-5*jobs) {
		t.Fatal(balance)
	}
}
func TestCraftingBlocksOutpostStrike(t *testing.T) {
	s, ctx, a, planet, post := assaultFixture(t)
	r, job := preparedMission(t, s, ctx, a, 1)
	hit := assaultInput(t, ctx, s, a, planet, post, "strike")
	if _, err := r.Start(ctx, a, job); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewOutpostRepository(s.pool).Strike(ctx, a, hit); !errors.Is(err, crafting.ErrBusy) {
		t.Fatalf("strike while busy: %v", err)
	}
	craftDue(t, s, ctx)
	if _, err := db.NewOutpostRepository(s.pool).Strike(ctx, a, hit); err != nil {
		t.Fatalf("strike after deadline: %v", err)
	}
}
