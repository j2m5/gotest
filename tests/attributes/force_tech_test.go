package attributes_test

import (
	"gotest/internal/attributes"
	"gotest/internal/item"
	"math"
	"testing"
)

func TestForceTechSummaryIncludesCombinedPower(t *testing.T) {
	s, err := attributes.Calculate(item.Stats{Power: 10, Mastery: 10, ForceTechPower: 20}, item.Stats{}, 100)
	if err != nil || s.DamageBonus != 5 || s.HealingBonus != 4 || s.ForceTechDamageBonus != 9 || s.ForceTechHealingBonus != 7 || s.WeaponDamage != 0 {
		t.Fatalf("%+v %v", s, err)
	}
	s, err = attributes.Calculate(item.Stats{Power: math.MaxInt32, ForceTechPower: math.MaxInt32}, item.Stats{}, 100)
	if err != nil || s.ForceTechDamageBonus != 987842478 || s.ForceTechHealingBonus != 730144440 {
		t.Fatalf("%+v %v", s, err)
	}
}
