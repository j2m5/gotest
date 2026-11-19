// Package attributes provides bounded, database-independent character stat calculations.
package attributes

import (
	"errors"
	"math"

	"gotest/internal/item"
)

var ErrInvalidStats = errors.New("attributes: invalid stats")

// Summary is the calculated contribution of equipment and the resulting combat values.
type Summary struct {
	WeaponDamage          int        `json:"weapon_damage"`
	ForceTechDamageBonus  int        `json:"force_tech_damage_bonus"`
	ForceTechHealingBonus int        `json:"force_tech_healing_bonus"`
	Base                  item.Stats `json:"base"`
	Equipment             item.Stats `json:"equipment"`
	Total                 item.Stats `json:"total"`
	BaseHP                int        `json:"base_hp"`
	HP                    int        `json:"hp"`
	HealthBonus           int        `json:"health_bonus"`
	DamageBonus           int        `json:"damage_bonus"`
	HealingBonus          int        `json:"healing_bonus"`
	ArmorReduction        float64    `json:"armor_reduction"`
	Secondary             Secondary  `json:"secondary"`
}

func fields(s item.Stats) [11]int {
	return [11]int{s.Mastery, s.Endurance, s.Power, s.ForceTechPower, s.Accuracy, s.Alacrity, s.Critical, s.Defense, s.Shield, s.Absorption, s.ArmorRating}
}
func fromFields(v [11]int) item.Stats {
	return item.Stats{Mastery: v[0], Endurance: v[1], Power: v[2], ForceTechPower: v[3], Accuracy: v[4], Alacrity: v[5], Critical: v[6], Defense: v[7], Shield: v[8], Absorption: v[9], ArmorRating: v[10]}
}

func ceilRatio(a, b, denom int64) int {
	if a < 0 || b < 0 {
		return 0
	}
	// Inputs are bounded int32 at call sites; these products fit int64.
	n := a + b
	if n == 0 {
		return 0
	}
	v := (n + denom - 1) / denom
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(v)
}

func rating(n int) int64 {
	if n <= 0 {
		return 0
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int64(n)
}

func BonusDamage(power, mastery int) int {
	return ceilRatio(23*rating(power), 20*rating(mastery), 100)
}
func BonusHealing(power, mastery int) int {
	return ceilRatio(17*rating(power), 14*rating(mastery), 100)
}

func ForceTechBonusDamage(power, mastery, forceTechPower int) int {
	return ceilRatio(23*(rating(power)+rating(forceTechPower)), 20*rating(mastery), 100)
}

func ForceTechBonusHealing(power, mastery, forceTechPower int) int {
	return ceilRatio(17*(rating(power)+rating(forceTechPower)), 14*rating(mastery), 100)
}

// Calculate validates both stat sets and derives their bounded totals and bonuses.
func Calculate(base, gear item.Stats, baseHP int) (Summary, error) {
	b, g := fields(base), fields(gear)
	var t [11]int
	for i := range b {
		if b[i] < 0 || g[i] < 0 || b[i] > math.MaxInt32 || g[i] > math.MaxInt32 || b[i] > math.MaxInt32-g[i] {
			return Summary{}, ErrInvalidStats
		}
		t[i] = b[i] + g[i]
	}
	if baseHP <= 0 || baseHP > math.MaxInt32 || g[1] > math.MaxInt32/14 {
		return Summary{}, ErrInvalidStats
	}
	bonus := g[1] * 14
	if baseHP > math.MaxInt32-bonus {
		return Summary{}, ErrInvalidStats
	}
	total := fromFields(t)
	secondary, err := SecondaryFor(total)
	if err != nil {
		return Summary{}, err
	}
	armor := total.ArmorRating
	reduction := 100 * float64(armor) / (100 + float64(armor))
	return Summary{Base: base, Equipment: gear, Total: total, BaseHP: baseHP, HP: baseHP + bonus, HealthBonus: bonus,
		ForceTechDamageBonus: ForceTechBonusDamage(total.Power, total.Mastery, total.ForceTechPower), ForceTechHealingBonus: ForceTechBonusHealing(total.Power, total.Mastery, total.ForceTechPower),
		DamageBonus: BonusDamage(total.Power, total.Mastery), HealingBonus: BonusHealing(total.Power, total.Mastery), ArmorReduction: reduction, Secondary: secondary}, nil
}

// MitigatedEffect applies the project's provisional armor curve, with bounded positive output.
func MitigatedEffect(base, bonus, armor int) int {
	if base <= 0 {
		return 0
	}
	amount := rating(base) + rating(bonus)
	a := rating(armor)
	result := amount * 100 / (100 + a)
	if result < 1 {
		result = 1
	}
	if result > math.MaxInt32 {
		result = math.MaxInt32
	}
	return int(result)
}
