package attributes_test

import (
	"errors"
	"math"
	"testing"

	"gotest/internal/attributes"
	"gotest/internal/item"
)

func TestCalculateAndBonuses(t *testing.T) {
	s, err := attributes.Calculate(item.Stats{Mastery: 6, Endurance: 10, Power: 4, ArmorRating: 100}, item.Stats{Mastery: 12, Endurance: 10, Power: 8, ArmorRating: 300}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if s.BaseHP != 100 || s.HP != 240 || s.HealthBonus != 140 || s.Total.Mastery != 18 || s.Total.Power != 12 || s.ArmorReduction != 80 {
		t.Fatalf("unexpected summary: %+v", s)
	}
	if got := attributes.BonusDamage(12, 18); got != 7 {
		t.Fatalf("damage bonus=%d, want 7", got)
	}
	if got := attributes.BonusHealing(12, 18); got != 5 {
		t.Fatalf("healing bonus=%d, want 5", got)
	}
}

func TestCalculateRejectsInvalidAndOverflow(t *testing.T) {
	if _, err := attributes.Calculate(item.Stats{Power: -1}, item.Stats{}, 100); !errors.Is(err, attributes.ErrInvalidStats) {
		t.Fatalf("negative stats err=%v", err)
	}
	if _, err := attributes.Calculate(item.Stats{Power: math.MaxInt32}, item.Stats{Power: 1}, 100); !errors.Is(err, attributes.ErrInvalidStats) {
		t.Fatalf("total overflow err=%v", err)
	}
	if _, err := attributes.Calculate(item.Stats{}, item.Stats{Endurance: math.MaxInt32}, 100); !errors.Is(err, attributes.ErrInvalidStats) {
		t.Fatalf("bonus overflow err=%v", err)
	}
	if _, err := attributes.Calculate(item.Stats{}, item.Stats{}, 0); !errors.Is(err, attributes.ErrInvalidStats) {
		t.Fatalf("invalid base HP err=%v", err)
	}
}

func TestBonusAndMitigationBounds(t *testing.T) {
	if attributes.BonusDamage(-1, 20) != 4 || attributes.BonusHealing(math.MaxInt32, math.MaxInt32) <= 0 {
		t.Fatal("bonus bounds incorrect")
	}
	if got := attributes.MitigatedEffect(100, 0, 100); got != 50 {
		t.Fatalf("mitigation=%d", got)
	}
	if got := attributes.MitigatedEffect(1, 0, math.MaxInt32); got != 1 {
		t.Fatalf("positive effect should clamp to one, got %d", got)
	}
	if got := attributes.MitigatedEffect(math.MaxInt32, math.MaxInt32, 0); got != math.MaxInt32 {
		t.Fatalf("effect should clamp to int32, got %d", got)
	}
	if got := attributes.MitigatedEffect(math.MaxInt32, math.MaxInt32, 100); got != math.MaxInt32 {
		t.Fatalf("clamp should happen after armor: got %d", got)
	}
	if attributes.MitigatedEffect(0, 50, 0) != 0 {
		t.Fatal("zero base effect should remain zero")
	}
}
