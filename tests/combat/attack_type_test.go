package combat_test

import (
	"encoding/json"
	"gotest/internal/ability"
	"gotest/internal/attributes"
	"gotest/internal/combat"
	"math"
	"reflect"
	"testing"
	"time"
)

func schoolFrame(t *testing.T) combat.Frame {
	f := engineFrame(t)
	f.Rules.Version = 4
	f.Rules.Secondary = &attributes.Secondary{AccuracyPercent: 100}
	f.Secondary = attributes.Secondary{AccuracyPercent: 100}
	f.Power, f.Mastery, f.ForceTechPower, f.WeaponDamage = 10, 10, 20, 7
	f.Resources.Health.Current = 10
	return f
}

func TestAttackSchoolsScaleEffects(t *testing.T) {
	for _, school := range []ability.AttackType{ability.Melee, ability.Ranged, ability.Force, ability.Tech} {
		t.Run(string(school), func(t *testing.T) {
			f := schoolFrame(t)
			_, e, err := combat.PlayerEffect(f, ability.Definition{AttackType: school, Damage: 15, Heal: 10}, f.Battle.CreatedAt)
			wantDamage, wantHeal := 27, 14
			if school == ability.Force || school == ability.Tech {
				wantDamage, wantHeal = 24, 17
			}
			if err != nil || e.Damage != wantDamage || e.Healing != wantHeal || e.AttackType != school {
				t.Fatalf("%+v %v", e, err)
			}
		})
	}
}

func TestAttackSchoolsRequireValidTypeOnlyForV4(t *testing.T) {
	for _, school := range []ability.AttackType{"", "invalid"} {
		f := schoolFrame(t)
		if _, _, err := combat.PlayerEffect(f, ability.Definition{AttackType: school, Damage: 15}, f.Battle.CreatedAt); err == nil {
			t.Fatal("invalid school accepted")
		}
	}
	for _, version := range []int{1, 2, 3} {
		f := schoolFrame(t)
		f.Rules.Version = version
		if version < 3 {
			f.Rules.Secondary = nil
		}
		original := f
		original.ForceTechPower = 0
		original.WeaponDamage = 0
		_, a, err := combat.PlayerEffect(f, ability.Definition{AttackType: ability.Force, Damage: 15, Heal: 10}, f.Battle.CreatedAt)
		_, b, otherErr := combat.PlayerEffect(original, ability.Definition{Damage: 15, Heal: 10}, f.Battle.CreatedAt)
		if err != nil || otherErr != nil || !reflect.DeepEqual(a, b) || a.AttackType != "" {
			t.Fatalf("v%d parity: %+v %+v %v %v", version, a, b, err, otherErr)
		}
	}
}

func TestAttackSchoolsPreserveZeroAndBoundEffects(t *testing.T) {
	for _, school := range []ability.AttackType{ability.Melee, ability.Ranged, ability.Force, ability.Tech} {
		f := schoolFrame(t)
		f.Power, f.Mastery, f.ForceTechPower, f.WeaponDamage = math.MaxInt32, math.MaxInt32, math.MaxInt32, math.MaxInt32
		f.Battle.NPC.HP, f.Battle.NPC.HPCurrent = math.MaxInt32, math.MaxInt32
		f.Resources.Health.Maximum = math.MaxInt32
		_, e, err := combat.PlayerEffect(f, ability.Definition{AttackType: school}, f.Battle.CreatedAt)
		if err != nil || e.Damage != 0 || e.Healing != 0 {
			t.Fatalf("phantom effect: %+v %v", e, err)
		}
		_, e, err = combat.PlayerEffect(f, ability.Definition{AttackType: school, Damage: math.MaxInt32, Heal: math.MaxInt32}, f.Battle.CreatedAt)
		if err != nil || e.Damage != math.MaxInt32 || e.Healing != math.MaxInt32-10 {
			t.Fatalf("overflow: %+v %v", e, err)
		}
	}
	// Combined Power+ForceTechPower must not clamp before applying coefficients.
	f := schoolFrame(t)
	f.Power, f.Mastery, f.ForceTechPower = math.MaxInt32, 0, math.MaxInt32
	f.Battle.NPC.HP, f.Battle.NPC.HPCurrent = math.MaxInt32, math.MaxInt32
	_, e, err := combat.PlayerEffect(f, ability.Definition{AttackType: ability.Tech, Damage: 1}, f.Battle.CreatedAt)
	if err != nil || e.Damage != 987842479 {
		t.Fatalf("combined power: %+v %v", e, err)
	}
}

func TestV4NPCTypesAndTimersKeepV3Results(t *testing.T) {
	f := schoolFrame(t)
	f.Resources.Health.Current = 100
	for i := range f.Rules.Pattern {
		f.Rules.Pattern[i].AttackType = ability.Melee
	}
	a, events, err := combat.Advance(f, f.Battle.CreatedAt.Add(7*time.Second))
	if err != nil || len(events) != 3 {
		t.Fatalf("%+v %v", events, err)
	}
	old := f
	old.Rules.Version = 3
	b, legacy, err := combat.Advance(old, f.Battle.CreatedAt.Add(7*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for i := range events {
		if events[i].AttackType != ability.Melee || legacy[i].AttackType != "" {
			t.Fatal(events, legacy)
		}
		events[i].AttackType = ""
	}
	a.Rules.Version = 3
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(events, legacy) {
		t.Fatal("v4 changed NPC arithmetic or timers")
	}
}

func TestNewRulesRequireSchoolsAndOldJSONOmitsThem(t *testing.T) {
	r, err := combat.RulesFor(1, "normal")
	if err != nil || r.Version != 4 || r.Validate() != nil {
		t.Fatal(r, err)
	}
	for _, s := range r.Pattern {
		if s.AttackType != ability.Melee {
			t.Fatal(s)
		}
	}
	r.Pattern[0].AttackType = ""
	if r.Validate() == nil {
		t.Fatal("missing type accepted")
	}
	r.Version = 3
	if r.Validate() != nil {
		t.Fatal("legacy type required")
	}
	raw, _ := json.Marshal(combat.Event{})
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	if _, ok := fields["attack_type"]; ok {
		t.Fatal(string(raw))
	}
}
