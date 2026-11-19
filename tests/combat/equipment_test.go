package combat_test

import (
	"gotest/internal/ability"
	"gotest/internal/combat"
	"testing"
)

func TestEquipmentCombatUsesArmorAndCalculatorBonuses(t *testing.T) {
	f := engineFrame(t)
	f.Power, f.Mastery = 10, 10
	if f.Rules.Version != 2 {
		t.Fatalf("new encounter rules version %d", f.Rules.Version)
	}
	f.Defense = 1000000
	_, events, err := combat.Advance(f, f.NextActionAt)
	if err != nil || events[0].Damage != 6 {
		t.Fatalf("Defense reduced new-rule damage: %+v %v", events, err)
	}
	f.ArmorRating = 100
	_, events, err = combat.Advance(f, f.NextActionAt)
	if err != nil || events[0].Damage != 3 {
		t.Fatalf("Armor ignored: %+v %v", events, err)
	}
	f.Rules.ArmorRating = 100
	f.Resources.Health.Current = 50
	_, event, err := combat.PlayerEffect(f, ability.Definition{Damage: 15, Heal: 10, Code: "hit", Name: "Hit"}, f.Battle.CreatedAt)
	if err != nil || event.Damage != 10 || event.Healing != 14 {
		t.Fatalf("calculator coefficients: %+v %v", event, err)
	}
}

func TestEquipmentCombatRetainsLegacyRuleExecution(t *testing.T) {
	f := engineFrame(t)
	f.Power, f.Mastery = 10, 10
	f.Rules.Version = 1
	f.Rules.Defense = 100
	f.Rules.ArmorRating = 0
	f.Defense = 100
	f.ArmorRating = 0
	_, events, err := combat.Advance(f, f.NextActionAt)
	if err != nil || events[0].Damage != 3 {
		t.Fatalf("legacy defense: %+v %v", events, err)
	}
	f.Resources.Health.Current = 50
	_, event, err := combat.PlayerEffect(f, ability.Definition{Damage: 15, Heal: 10, Code: "hit", Name: "Hit"}, f.Battle.CreatedAt)
	if err != nil || event.Damage != 9 || event.Healing != 13 {
		t.Fatalf("legacy coefficients: %+v %v", event, err)
	}
}
