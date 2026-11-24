package combat

import (
	"math"
	"time"

	"gotest/internal/ability"
	"gotest/internal/attributes"
	"gotest/internal/character"
	"gotest/internal/loot"
)

type AchievementReward struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CartelCoins int64  `json:"cartel_coins,string"`
}

type Event struct {
	AttackType      ability.AttackType `json:"attack_type,omitempty"`
	Sequence        int                `json:"sequence"`
	Kind            string             `json:"kind"`
	Actor           string             `json:"actor"`
	AbilityCode     string             `json:"ability_code"`
	AbilityName     string             `json:"ability_name"`
	Damage          int                `json:"damage"`
	Healing         int                `json:"healing"`
	Outcome         string             `json:"outcome,omitempty"`
	Absorbed        int                `json:"absorbed,omitempty"`
	HealingCritical bool               `json:"healing_critical,omitempty"`
	CharacterHP     int                `json:"character_hp"`
	CharacterMP     int                `json:"character_mp"`
	NPCHP           int                `json:"npc_hp"`
	Experience      int64              `json:"experience,string"`
	Credits         int64              `json:"credits,string"`
	Achievement     *AchievementReward `json:"achievement,omitempty"`
	Loot            *loot.Reward       `json:"loot,omitempty"`
	OccurredAt      time.Time          `json:"occurred_at"`
}

// Frame is owned by one locked transaction. Advance is deterministic and does no
// IO; missed ticks and live ticks use exactly the same resource arithmetic.
type Frame struct {
	Battle                       Battle
	Rules                        Rules
	Resources                    character.Resources
	Defense                      int
	ArmorRating                  int
	Power, Mastery               int
	WeaponDamage, ForceTechPower int
	Secondary                    attributes.Secondary
	RollSeed                     [32]byte
	PatternStep                  int
	NextActionAt                 time.Time
	ExpiresAt                    time.Time
	Sequence                     int
}

func (f *Frame) Record(event Event) Event {
	f.Sequence++
	event.Sequence = f.Sequence
	event.CharacterHP, _ = character.RecoverResourceWithRemainder(f.Resources.Health.Current, f.Resources.Health.Maximum, f.Resources.Health.Remainder, f.Resources.Health.UpdatedAt, event.OccurredAt, character.HealthRecoveryPeriod)
	event.CharacterMP, _ = character.RecoverResourceWithRemainder(f.Resources.Energy.Current, f.Resources.Energy.Maximum, f.Resources.Energy.Remainder, f.Resources.Energy.UpdatedAt, event.OccurredAt, character.EnergyRecoveryPeriod)
	event.NPCHP = f.Battle.NPC.HPCurrent
	return event
}

func (f *Frame) Finish(status Status, at time.Time) {
	f.Battle.Status, f.Battle.EndedAt, f.NextActionAt = status, &at, time.Time{}
	if status != Won {
		f.Battle.NPC.HPCurrent = f.Battle.NPC.HP
	}
}

func Advance(frame Frame, now time.Time) (Frame, []Event, error) {
	if frame.Battle.Status != Active {
		return frame, nil, nil
	}
	if err := frame.Rules.Validate(); err != nil {
		return frame, nil, err
	}
	if frame.NextActionAt.IsZero() || !frame.NextActionAt.After(frame.Battle.CreatedAt) ||
		!frame.ExpiresAt.After(frame.Battle.CreatedAt) || frame.ExpiresAt.Sub(frame.Battle.CreatedAt) > time.Duration(MaxBattleMilliseconds)*time.Millisecond ||
		frame.PatternStep < 0 || frame.PatternStep > math.MaxInt32-601 || frame.Sequence < 0 || frame.Sequence > math.MaxInt32-602 || frame.Defense < 0 || frame.Defense > math.MaxInt32 {
		return frame, nil, ErrInvalidState
	}
	if frame.ArmorRating < 0 || frame.ArmorRating > math.MaxInt32 {
		return frame, nil, ErrInvalidState
	}
	if frame.Rules.Version >= 3 && frame.Secondary.Validate() != nil {
		return frame, nil, ErrInvalidState
	}
	f := frame
	var events []Event
	for count := 0; count <= 600; count++ {
		if !now.Before(f.ExpiresAt) && !f.ExpiresAt.After(f.NextActionAt) {
			f.Finish(Expired, f.ExpiresAt)
			events = append(events, f.Record(Event{Kind: "expired", Actor: "system", OccurredAt: f.ExpiresAt}))
			return f, events, nil
		}
		if now.Before(f.NextActionAt) {
			return f, events, nil
		}
		at := f.NextActionAt
		step := f.Rules.Pattern[f.PatternStep%len(f.Rules.Pattern)]
		before, _ := character.RecoverResourceWithRemainder(f.Resources.Health.Current, f.Resources.Health.Maximum, f.Resources.Health.Remainder, f.Resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
		var err error
		damage := Damage(step.Damage, 0, 0, f.Defense)
		if f.Rules.Version == 2 {
			damage = attributes.MitigatedEffect(step.Damage, 0, f.ArmorRating)
		}
		var outcome string
		var absorbed int
		if f.Rules.Version >= 3 {
			result, resolveErr := ResolveAttack(step.Damage, 0, f.ArmorRating, *f.Rules.Secondary, f.Secondary, Roll(f.RollSeed, f.Sequence+1, "hit"), Roll(f.RollSeed, f.Sequence+1, "quality"))
			if resolveErr != nil {
				return frame, nil, resolveErr
			}
			damage, outcome, absorbed = result.Damage, result.Outcome, result.Absorbed
		}
		f.Resources, err = character.ChangeResources(f.Resources, character.ResourceChange{HP: -damage}, at)
		if err != nil {
			return frame, nil, err
		}
		after, _ := character.RecoverResourceWithRemainder(f.Resources.Health.Current, f.Resources.Health.Maximum, f.Resources.Health.Remainder, f.Resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
		var attackType ability.AttackType
		if f.Rules.Version == 4 {
			attackType = step.AttackType
		}
		events = append(events, f.Record(Event{AttackType: attackType, Kind: "npc_ability", Actor: "npc", AbilityCode: step.Code, AbilityName: step.Name, Damage: before - after, Outcome: outcome, Absorbed: absorbed, OccurredAt: at}))
		f.PatternStep++
		if after == 0 {
			f.Finish(Defeated, at)
			events = append(events, f.Record(Event{Kind: "defeated", Actor: "system", OccurredAt: at}))
			return f, events, nil
		}
		f.NextActionAt = at.Add(time.Duration(f.Rules.Pattern[f.PatternStep%len(f.Rules.Pattern)].DelayMS) * time.Millisecond)
	}
	return frame, nil, ErrInvalidState
}

func PlayerEffect(frame Frame, skill ability.Definition, at time.Time) (Frame, Event, error) {
	damage, heal, power, mastery := skill.Damage, skill.Heal, frame.Power, frame.Mastery
	if frame.Battle.Status != Active {
		return frame, Event{}, ErrFinished
	}
	if frame.Rules.Version == 4 && (!skill.AttackType.Valid() || !validEffect(frame.WeaponDamage) || !validEffect(frame.ForceTechPower) || !validEffect(power) || !validEffect(mastery)) {
		return frame, Event{}, ErrInvalidState
	}
	damageBonus, healingBonus := attributes.BonusDamage(power, mastery), attributes.BonusHealing(power, mastery)
	var attackType ability.AttackType
	if frame.Rules.Version == 4 {
		attackType = skill.AttackType
		if attackType == ability.Force || attackType == ability.Tech {
			damageBonus = attributes.ForceTechBonusDamage(power, mastery, frame.ForceTechPower)
			healingBonus = attributes.ForceTechBonusHealing(power, mastery, frame.ForceTechPower)
		} else {
			damageBonus = int(min(int64(math.MaxInt32), int64(damageBonus)+int64(frame.WeaponDamage)))
		}
	}
	f := frame
	damageEffect, healEffect := Damage(damage, power, mastery, f.Rules.Defense), Damage(heal, power, mastery, 0)
	if f.Rules.Version == 2 {
		damageEffect = attributes.MitigatedEffect(damage, attributes.BonusDamage(power, mastery), f.Rules.ArmorRating)
		healEffect = attributes.MitigatedEffect(heal, attributes.BonusHealing(power, mastery), 0)
	}
	var outcome string
	var absorbed int
	var healingCritical bool
	if f.Rules.Version >= 3 {
		if err := f.Rules.Validate(); err != nil {
			return frame, Event{}, err
		}
		if f.Sequence < 0 || f.Sequence > math.MaxInt32-2 {
			return frame, Event{}, ErrInvalidState
		}
		result, err := ResolveAttack(damage, damageBonus, f.Rules.ArmorRating, f.Secondary, *f.Rules.Secondary, Roll(f.RollSeed, f.Sequence+1, "hit"), Roll(f.RollSeed, f.Sequence+1, "quality"))
		if err != nil {
			return frame, Event{}, err
		}
		damageEffect, outcome, absorbed = result.Damage, result.Outcome, result.Absorbed
		healEffect, healingCritical, err = ResolveHealing(heal, healingBonus, f.Secondary, Roll(f.RollSeed, f.Sequence+1, "healing"))
		if err != nil {
			return frame, Event{}, err
		}
	}
	actualDamage := min(f.Battle.NPC.HPCurrent, damageEffect)
	f.Battle.NPC.HPCurrent -= actualDamage
	before, _ := character.RecoverResourceWithRemainder(f.Resources.Health.Current, f.Resources.Health.Maximum, f.Resources.Health.Remainder, f.Resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
	var err error
	f.Resources, err = character.ChangeResources(f.Resources, character.ResourceChange{HP: healEffect}, at)
	if err != nil {
		return frame, Event{}, err
	}
	after, _ := character.RecoverResourceWithRemainder(f.Resources.Health.Current, f.Resources.Health.Maximum, f.Resources.Health.Remainder, f.Resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
	if f.Battle.NPC.HPCurrent == 0 {
		f.Finish(Won, at)
	}
	event := f.Record(Event{AttackType: attackType, Kind: "player_ability", Actor: "player", AbilityCode: skill.Code, AbilityName: skill.Name, Damage: actualDamage, Healing: after - before, Outcome: outcome, Absorbed: absorbed, HealingCritical: healingCritical, OccurredAt: at})
	return f, event, nil
}
