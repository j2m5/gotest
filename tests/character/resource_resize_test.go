package character_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"gotest/internal/character"
)

func TestResizeHealthPreservesRatioAndEnergy(t *testing.T) {
	at := time.Unix(1000, 0).UTC()
	resources := character.Resources{Health: character.Resource{Current: 50, Maximum: 100, Remainder: 123, UpdatedAt: at}, Energy: character.Resource{Current: 7, Maximum: 10, Remainder: 42, UpdatedAt: at}}
	next, err := character.ResizeHealth(resources, 200, at)
	if err != nil {
		t.Fatal(err)
	}
	if next.Health.Current != 100 || next.Health.Remainder != 246 {
		t.Fatalf("resized health=%+v", next.Health)
	}
	if next.Energy != resources.Energy {
		t.Fatalf("energy changed: %+v", next.Energy)
	}
}

func TestResizeHealthRepeatedChangesDoNotHeal(t *testing.T) {
	at := time.Unix(1000, 0).UTC()
	r := character.Resources{Health: character.Resource{Current: 2, Maximum: 3, Remainder: 299999, UpdatedAt: at}, Energy: character.Resource{Maximum: 1, UpdatedAt: at}}
	for i := 0; i < 100; i++ {
		var err error
		r, err = character.ResizeHealth(r, 4, at)
		if err != nil {
			t.Fatal(err)
		}
		r, err = character.ResizeHealth(r, 3, at)
		if err != nil {
			t.Fatal(err)
		}
	}
	if r.Health.Current != 2 || r.Health.Remainder > 299999 {
		t.Fatalf("round trip gained health: %+v", r.Health)
	}
}

func TestResizeHealthSettlesAtOldMaxAndNeverMovesClockBack(t *testing.T) {
	old := time.Unix(1000, 0).UTC()
	r := character.Resources{Health: character.Resource{Current: 50, Maximum: 100, UpdatedAt: old}, Energy: character.Resource{Maximum: 1, UpdatedAt: old}}
	next, err := character.ResizeHealth(r, 200, old.Add(5*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if next.Health.Current != 200 || next.Health.Remainder != 0 {
		t.Fatalf("did not settle old full recovery: %+v", next.Health)
	}
	next, err = character.ResizeHealth(next, 100, old)
	if err != nil {
		t.Fatal(err)
	}
	if next.Health.UpdatedAt.Before(old.Add(5 * time.Minute)) {
		t.Fatalf("clock moved backwards: %v", next.Health.UpdatedAt)
	}
}

func TestResizeHealthNoopAndValidation(t *testing.T) {
	at := time.Unix(1000, 0).UTC()
	r := character.Resources{Health: character.Resource{Current: 1, Maximum: 2, Remainder: 123, UpdatedAt: at}, Energy: character.Resource{Maximum: 1, UpdatedAt: at}}
	next, err := character.ResizeHealth(r, 2, at.Add(time.Hour))
	if err != nil || next != r {
		t.Fatalf("same maximum must be unchanged: %+v %v", next, err)
	}
	if _, err = character.ResizeHealth(r, 0, at); !errors.Is(err, character.ErrInvalidResourceChange) {
		t.Fatalf("bad max err=%v", err)
	}
	r.Health.Remainder = character.HealthRecoveryPeriod.Milliseconds()
	if _, err = character.ResizeHealth(r, 3, at); !errors.Is(err, character.ErrInvalidResourceChange) {
		t.Fatalf("bad resource err=%v", err)
	}
	r.Health = character.Resource{Current: math.MaxInt32, Maximum: math.MaxInt32, UpdatedAt: at}
	if _, err = character.ResizeHealth(r, math.MaxInt32, at); err != nil {
		t.Fatalf("valid huge equal max err=%v", err)
	}
	r.Health = character.Resource{UpdatedAt: at}
	next, err = character.ResizeHealth(r, 1, at)
	if err != nil || next.Health.Current != 0 {
		t.Fatalf("zero old maximum should remain empty: %+v %v", next.Health, err)
	}
}

func TestResizeHealthSubMillisecondAnchorNeverMovesBack(t *testing.T) {
	at := time.Unix(1000, 500_000).UTC()
	r := character.Resources{
		Health: character.Resource{Current: 1, Maximum: 2, UpdatedAt: at},
		Energy: character.Resource{Maximum: 1, UpdatedAt: at},
	}
	next, err := character.ResizeHealth(r, 4, at.Add(-time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	if next.Health.UpdatedAt.Before(at) {
		t.Fatalf("resize moved sub-millisecond anchor backwards: got %s, want at least %s", next.Health.UpdatedAt, at)
	}
}
