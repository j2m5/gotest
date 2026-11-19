package character

import (
	"math"
	"math/big"
	"time"
)

// ResizeHealth settles HP under its old maximum, then carries its exact sub-point
// fraction into the new maximum. Energy is deliberately preserved byte-for-byte.
func ResizeHealth(resources Resources, maximum int, at time.Time) (Resources, error) {
	valid := func(r Resource, period time.Duration) bool {
		return r.Maximum >= 0 && r.Maximum <= math.MaxInt32 && r.Current >= 0 && r.Current <= r.Maximum &&
			r.Remainder >= 0 && r.Remainder < period.Milliseconds() && (r.Current < r.Maximum || r.Remainder == 0)
	}
	if !valid(resources.Health, HealthRecoveryPeriod) || !valid(resources.Energy, EnergyRecoveryPeriod) || maximum <= 0 || maximum > math.MaxInt32 {
		return resources, ErrInvalidResourceChange
	}
	if maximum == resources.Health.Maximum {
		return resources, nil
	}
	old := resources.Health
	effectiveAt := at
	if old.UpdatedAt.After(effectiveAt) {
		effectiveAt = old.UpdatedAt
	}
	current, remainder := RecoverResourceWithRemainder(old.Current, old.Maximum, old.Remainder, old.UpdatedAt, effectiveAt, HealthRecoveryPeriod)
	updated := old
	updated.UpdatedAt = effectiveAt.Truncate(time.Millisecond)
	if updated.UpdatedAt.Before(old.UpdatedAt) {
		updated.UpdatedAt = old.UpdatedAt
	}
	updated.Maximum = maximum
	if old.Maximum == 0 {
		updated.Current, updated.Remainder = 0, 0
	} else if current == old.Maximum {
		updated.Current, updated.Remainder = maximum, 0
	} else if current == 0 && remainder == 0 {
		updated.Current, updated.Remainder = 0, 0
	} else {
		period := big.NewInt(HealthRecoveryPeriod.Milliseconds())
		units := new(big.Int).Mul(big.NewInt(int64(current)), period)
		units.Add(units, big.NewInt(remainder))
		units.Mul(units, big.NewInt(int64(maximum)))
		units.Quo(units, big.NewInt(int64(old.Maximum)))
		whole, frac := new(big.Int), new(big.Int)
		whole.QuoRem(units, period, frac)
		updated.Current, updated.Remainder = int(whole.Int64()), frac.Int64()
		if updated.Current >= maximum {
			updated.Current, updated.Remainder = maximum, 0
		}
	}
	resources.Health = updated
	return resources, nil
}
