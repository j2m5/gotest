package combat_test

import (
	"math"
	"reflect"
	"testing"
	"time"

	"gotest/internal/attributes"
	"gotest/internal/combat"
)

func TestSecondaryAttackTableAndAccuracyOvercap(t *testing.T) {
	attacker := attributes.Secondary{AccuracyPercent: 100, CriticalChance: 20, CriticalBonus: 50}
	target := attributes.Secondary{DefenseChance: 10, ShieldChance: 30, AbsorptionPercent: 50}
	for _, tc := range []struct {
		name                   string
		accuracy, hit, quality float64
		outcome                string
		damage, absorbed       int
	}{
		{"ordinary", 100, .9, .9, "hit", 50, 0},
		{"dodge", 100, .099, .9, "dodged", 0, 0},
		{"dodge boundary", 100, .1, .9, "hit", 50, 0},
		{"miss", 90, .099, .9, "miss", 0, 0},
		{"dodge after miss", 90, .15, .9, "dodged", 0, 0},
		{"extra accuracy offsets dodge", 110, 0, .9, "hit", 50, 0},
		{"partial offset", 105, .049, .9, "dodged", 0, 0},
		{"critical", 100, .9, .199, "critical", 75, 0},
		{"shield after critical range", 100, .9, .2, "shielded", 25, 25},
		{"shield boundary", 100, .9, .5, "hit", 50, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := attacker
			a.AccuracyPercent = tc.accuracy
			got, err := combat.ResolveAttack(80, 20, 100, a, target, tc.hit, tc.quality)
			if err != nil || got.Outcome != tc.outcome || got.Damage != tc.damage || got.Absorbed != tc.absorbed {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
	attacker.CriticalChance = 100
	target.ShieldChance = 100
	got, err := combat.ResolveAttack(100, 0, 0, attacker, target, .9, .999)
	if err != nil || got.Outcome != "critical" || got.Damage != 150 {
		t.Fatalf("shield displaced critical: %+v %v", got, err)
	}
}

func TestSecondaryEffectBoundariesAndHealing(t *testing.T) {
	a := attributes.Secondary{AccuracyPercent: 100, CriticalChance: 100, CriticalBonus: 50}
	d := attributes.Secondary{}
	got, err := combat.ResolveAttack(math.MaxInt32, math.MaxInt32, 100, a, d, .5, .5)
	if err != nil || got.Damage != math.MaxInt32 {
		t.Fatalf("clamped before mitigation: %+v %v", got, err)
	}
	got, err = combat.ResolveAttack(0, 100, 0, a, d, .5, .5)
	if err != nil || got.Damage != 0 || got.Outcome != "" {
		t.Fatalf("non-damaging ability gained attack: %+v %v", got, err)
	}
	heal, critical, err := combat.ResolveHealing(10, 4, a, .5)
	if err != nil || heal != 21 || !critical {
		t.Fatalf("heal %d %v %v", heal, critical, err)
	}
	heal, critical, err = combat.ResolveHealing(0, 4, a, .5)
	if err != nil || heal != 0 || critical {
		t.Fatalf("implicit heal %d %v %v", heal, critical, err)
	}
	a.CriticalChance = 0
	d.ShieldChance = 100
	d.AbsorptionPercent = 100
	got, err = combat.ResolveAttack(10, 0, 0, a, d, .5, .5)
	if err != nil || got.Damage != 0 || got.Absorbed != 10 || got.Outcome != "shielded" {
		t.Fatalf("full absorb %+v %v", got, err)
	}
	for _, roll := range []float64{-1, 1, math.NaN(), math.Inf(1)} {
		if _, err = combat.ResolveAttack(10, 0, 0, a, d, roll, .5); err == nil {
			t.Fatalf("invalid roll %v", roll)
		}
	}
	d.ShieldChance = math.NaN()
	if _, err = combat.ResolveAttack(10, 0, 0, a, d, .5, .5); err == nil {
		t.Fatal("invalid secondary stats accepted")
	}
}

func TestSecondaryRollStreamsAndCatchUp(t *testing.T) {
	f := engineFrame(t)
	f.Rules.Version = 3
	f.Rules.Secondary = &attributes.Secondary{AccuracyPercent: 100, CriticalChance: 20, CriticalBonus: 50}
	f.Secondary = attributes.Secondary{AccuracyPercent: 100, DefenseChance: 20, ShieldChance: 20, AbsorptionPercent: 40}
	f.RollSeed = [32]byte{7, 13, 21}
	for seq := 1; seq < 500; seq++ {
		a := combat.Roll(f.RollSeed, seq, "hit")
		if a < 0 || a >= 1 || a != combat.Roll(f.RollSeed, seq, "hit") {
			t.Fatalf("unstable roll %v", a)
		}
		if a == combat.Roll(f.RollSeed, seq, "quality") || a == combat.Roll(f.RollSeed, seq+1, "hit") {
			t.Fatal("reused random stream")
		}
	}
	bulk, events, err := combat.Advance(f, f.Battle.CreatedAt.Add(7*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	one := f
	var individual []combat.Event
	for _, sec := range []int{2, 4, 7} {
		var next []combat.Event
		one, next, err = combat.Advance(one, f.Battle.CreatedAt.Add(time.Duration(sec)*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		individual = append(individual, next...)
	}
	if !reflect.DeepEqual(bulk, one) || !reflect.DeepEqual(events, individual) {
		t.Fatal("catch-up rerolled attacks")
	}
	for _, e := range events {
		if e.Kind == "npc_ability" && e.Outcome == "" {
			t.Fatal("missing outcome")
		}
	}
	// Pure replay of the same pre-commit frame must produce identical results.
	other, again, err := combat.Advance(f, f.Battle.CreatedAt.Add(7*time.Second))
	if err != nil || !reflect.DeepEqual(other, bulk) || !reflect.DeepEqual(again, events) {
		t.Fatal("same seed/state rerolled")
	}
}

func TestSecondaryDodgeDoesNotTurnRegenerationIntoDamageOrDeath(t *testing.T) {
	f := engineFrame(t)
	f.Rules.Version = 3
	f.Rules.Secondary = &attributes.Secondary{AccuracyPercent: 100}
	f.Secondary = attributes.Secondary{DefenseChance: 100}
	f.Resources.Health.Current = 0
	f.Resources.Health.UpdatedAt = f.Battle.CreatedAt.Add(-time.Minute)
	next, events, err := combat.Advance(f, f.NextActionAt)
	if err != nil || len(events) != 1 || events[0].Outcome != "dodged" || events[0].Damage != 0 || events[0].CharacterHP != 20 || next.Battle.Status != combat.Active {
		t.Fatalf("dodge must observe recovered HP: %+v %+v %v", next, events, err)
	}
	if next.Resources != f.Resources {
		t.Fatal("dodging reset passive regeneration")
	}
}
