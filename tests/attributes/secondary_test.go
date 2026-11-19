package attributes_test

import (
	"errors"
	"math"
	"testing"

	"gotest/internal/attributes"
	"gotest/internal/item"
)

func TestSecondaryForZeroStatsReturnsBaseValues(t *testing.T) {
	got, err := attributes.SecondaryFor(item.Stats{})
	if err != nil {
		t.Fatal(err)
	}
	want := attributes.Secondary{AccuracyPercent: 100, CriticalChance: 5, CriticalBonus: 50, DefenseChance: 5, ShieldChance: 5, AbsorptionPercent: 20}
	if got != want {
		t.Fatalf("SecondaryFor(zero)=%+v, want %+v", got, want)
	}
}

func TestSecondaryForUsesLevel50RatingCurves(t *testing.T) {
	got, err := attributes.SecondaryFor(item.Stats{Critical: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.CriticalBonus-57.356865) > 0.000001 {
		t.Fatalf("critical bonus=%0.9f, want 57.356865", got.CriticalBonus)
	}
}

func TestSecondaryForUsesMasteryOnlyForCriticalChance(t *testing.T) {
	withMastery, err := attributes.SecondaryFor(item.Stats{Mastery: 1000})
	if err != nil {
		t.Fatal(err)
	}
	without, err := attributes.SecondaryFor(item.Stats{})
	if err != nil {
		t.Fatal(err)
	}
	if withMastery.CriticalChance <= without.CriticalChance {
		t.Fatalf("mastery did not raise critical chance: %+v", withMastery)
	}
	if withMastery.CriticalBonus != without.CriticalBonus {
		t.Fatalf("mastery changed critical bonus: got %v want %v", withMastery.CriticalBonus, without.CriticalBonus)
	}
}

func TestSecondaryForCurvesAreMonotonicAndBounded(t *testing.T) {
	low, _ := attributes.SecondaryFor(item.Stats{Accuracy: 1000, Critical: 1000, Defense: 1000, Shield: 1000, Absorption: 1000})
	high, _ := attributes.SecondaryFor(item.Stats{Accuracy: 2000, Critical: 2000, Defense: 2000, Shield: 2000, Absorption: 2000})
	if !(high.AccuracyPercent > low.AccuracyPercent && high.CriticalChance > low.CriticalChance && high.DefenseChance > low.DefenseChance && high.ShieldChance > low.ShieldChance && high.AbsorptionPercent > low.AbsorptionPercent) {
		t.Fatalf("ratings not monotonic: low=%+v high=%+v", low, high)
	}
	if high.AccuracyPercent >= 130 || high.CriticalChance >= 100 || high.CriticalBonus >= 100 || high.DefenseChance >= 100 || high.ShieldChance >= 100 || high.AbsorptionPercent >= 100 {
		t.Fatalf("curve exceeded its asymptotic cap: %+v", high)
	}
}

func TestSecondaryValidationAndInputBounds(t *testing.T) {
	valid := attributes.Secondary{AccuracyPercent: 100, CriticalChance: 5, CriticalBonus: 50, DefenseChance: 5, ShieldChance: 5, AbsorptionPercent: 20}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	invalid := []attributes.Secondary{{AccuracyPercent: math.NaN()}, {AccuracyPercent: 200.01}, {CriticalChance: math.Inf(1)}, {CriticalBonus: -1}, {DefenseChance: 101}, {ShieldChance: -1}, {AbsorptionPercent: 101}}
	for _, value := range invalid {
		if !errors.Is(value.Validate(), attributes.ErrInvalidStats) {
			t.Errorf("Validate(%+v) should reject", value)
		}
	}
	if _, err := attributes.SecondaryFor(item.Stats{Power: math.MaxInt32 + 1}); !errors.Is(err, attributes.ErrInvalidStats) {
		t.Fatalf("out of range stat error=%v", err)
	}
}

func TestCalculatePopulatesSecondaryFromCombinedTotals(t *testing.T) {
	got, err := attributes.Calculate(item.Stats{Accuracy: 400}, item.Stats{Accuracy: 600}, 100)
	if err != nil {
		t.Fatal(err)
	}
	want, err := attributes.SecondaryFor(item.Stats{Accuracy: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if got.Secondary != want {
		t.Fatalf("summary secondary=%+v, want %+v", got.Secondary, want)
	}
}
