package combat

import (
	"math"

	"gotest/internal/attributes"
)

type AttackResult struct {
	Damage, Absorbed int
	Outcome          string
}

func validRoll(v float64) bool { return !math.IsNaN(v) && v >= 0 && v < 1 }
func validEffect(v int) bool   { return v >= 0 && v <= math.MaxInt32 }
func boundedEffect(v float64) int {
	if v <= 0 {
		return 0
	}
	return int(min(float64(math.MaxInt32), max(1, math.Floor(v))))
}

// ResolveAttack uses one roll for miss/dodge and one for mutually exclusive
// critical/shield outcomes. Accuracy above 100 counters the target's defense.
// All mitigation is applied before the final integer rounding and storage cap.
func ResolveAttack(base, bonus, armor int, attacker, target attributes.Secondary, hit, quality float64) (AttackResult, error) {
	if !validEffect(base) || !validEffect(bonus) || !validEffect(armor) || attacker.Validate() != nil || target.Validate() != nil || !validRoll(hit) || !validRoll(quality) {
		return AttackResult{}, ErrInvalidState
	}
	if base == 0 {
		return AttackResult{}, nil
	}
	miss := max(0, 100-attacker.AccuracyPercent) / 100
	dodge := max(0, target.DefenseChance-max(0, attacker.AccuracyPercent-100)) / 100
	if hit < miss {
		return AttackResult{Outcome: "miss"}, nil
	}
	if hit < min(1, miss+dodge) {
		return AttackResult{Outcome: "dodged"}, nil
	}
	result := AttackResult{Outcome: "hit"}
	amount := float64(int64(base)+int64(bonus)) * 100 / (100 + float64(armor))
	critical := attacker.CriticalChance / 100
	if quality < critical {
		result.Outcome = "critical"
		amount *= 1 + attacker.CriticalBonus/100
	} else if quality < min(1, critical+target.ShieldChance/100) {
		result.Outcome = "shielded"
		after := amount * (1 - target.AbsorptionPercent/100)
		result.Absorbed = int(min(float64(math.MaxInt32), max(0, math.Floor(amount)-float64(boundedEffect(after)))))
		amount = after
	}
	result.Damage = boundedEffect(amount)
	return result, nil
}

// Healing has its own critical roll; accuracy, armor and shield do not apply.
func ResolveHealing(base, bonus int, attacker attributes.Secondary, roll float64) (int, bool, error) {
	if !validEffect(base) || !validEffect(bonus) || attacker.Validate() != nil || !validRoll(roll) {
		return 0, false, ErrInvalidState
	}
	if base == 0 {
		return 0, false, nil
	}
	amount := float64(int64(base) + int64(bonus))
	critical := roll < attacker.CriticalChance/100
	if critical {
		amount *= 1 + attacker.CriticalBonus/100
	}
	return boundedEffect(amount), critical, nil
}
