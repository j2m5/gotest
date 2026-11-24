package attributes

import (
	"math"

	"gotest/internal/item"
)

// Secondary contains percentage-based combat stats derived from rating totals.
type Secondary struct {
	AccuracyPercent   float64 `json:"accuracy_percent"`
	AlacrityPercent   float64 `json:"alacrity_percent"`
	CriticalChance    float64 `json:"critical_chance"`
	CriticalBonus     float64 `json:"critical_bonus"`
	DefenseChance     float64 `json:"defense_chance"`
	ShieldChance      float64 `json:"shield_chance"`
	AbsorptionPercent float64 `json:"absorption_percent"`
}

// Validate checks that secondary percentages are finite and within their supported ranges.
func (s Secondary) Validate() error {
	if !finiteInRange(s.AccuracyPercent, 0, 200) ||
		!ValidAlacrityPercent(s.AlacrityPercent) ||
		!finiteInRange(s.CriticalChance, 0, 100) ||
		!finiteInRange(s.CriticalBonus, 0, 100) ||
		!finiteInRange(s.DefenseChance, 0, 100) ||
		!finiteInRange(s.ShieldChance, 0, 100) ||
		!finiteInRange(s.AbsorptionPercent, 0, 100) {
		return ErrInvalidStats
	}
	return nil
}

// ValidAlacrityPercent includes the limiting value reached by large ratings.
func ValidAlacrityPercent(percent float64) bool { return finiteInRange(percent, 0, 30) }

func finiteInRange(v, min, max float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= min && v <= max
}

// ratingPercent converts a rating through the calculator's bounded exponential curve.
func ratingPercent(rating int, cap, divisor float64) float64 {
	if rating <= 0 {
		return 0
	}
	return -100 * cap * math.Expm1((float64(rating)/(50*divisor))*math.Log1p(-0.01/cap))
}

// SecondaryFor calculates secondary combat stats using the calculator's fixed level 50 curves.
func SecondaryFor(stats item.Stats) (Secondary, error) {
	for _, value := range fields(stats) {
		if value < 0 || value > math.MaxInt32 {
			return Secondary{}, ErrInvalidStats
		}
	}
	critical := ratingPercent(stats.Critical, .3, 2.41)
	masteryCritical := ratingPercent(stats.Mastery, .2, 12.93)
	result := Secondary{
		AccuracyPercent:   100 + ratingPercent(stats.Accuracy, .3, 3.2),
		AlacrityPercent:   ratingPercent(stats.Alacrity, .3, 3.2),
		CriticalChance:    5 + critical + masteryCritical,
		CriticalBonus:     50 + critical,
		DefenseChance:     5 + ratingPercent(stats.Defense, .3, 5),
		ShieldChance:      5 + ratingPercent(stats.Shield, .5, 2.079),
		AbsorptionPercent: 20 + ratingPercent(stats.Absorption, .5, 2.189),
	}
	if err := result.Validate(); err != nil {
		return Secondary{}, err
	}
	return result, nil
}
