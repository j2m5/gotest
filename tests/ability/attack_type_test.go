package ability_test

import (
	"encoding/json"
	"gotest/internal/ability"
	"testing"
)

func TestAttackTypeValidationAndDefinitionJSON(t *testing.T) {
	for _, school := range []ability.AttackType{ability.Melee, ability.Ranged, ability.Force, ability.Tech} {
		if !school.Valid() {
			t.Fatal(school)
		}
		raw, err := json.Marshal(ability.Definition{AttackType: school})
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err = json.Unmarshal(raw, &decoded); err != nil || decoded["attack_type"] != string(school) {
			t.Fatal(string(raw), err)
		}
	}
	for _, school := range []ability.AttackType{"", "MELEE", "magic"} {
		if school.Valid() {
			t.Fatal(school)
		}
	}
}
