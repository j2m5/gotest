package combat

import (
	"gotest/internal/ability"
	"gotest/internal/attributes"
	"math"
)

const MaxBattleMilliseconds int64 = 600000

// Rules is an immutable per-encounter snapshot. Changing the provisional balance
// below affects new encounters only; it is never supplied by a player's request.
type Rules struct {
	Version               int                   `json:"version"`
	PlayerAlacrityPercent float64               `json:"player_alacrity_percent,omitempty"`
	HP                    int                   `json:"hp"`
	Defense               int                   `json:"defense"`
	ArmorRating           int                   `json:"armor_rating,omitempty"`
	Secondary             *attributes.Secondary `json:"secondary,omitempty"`
	Experience            int64                 `json:"experience"`
	Credits               int64                 `json:"credits"`
	RespawnMS             int64                 `json:"respawn_ms"`
	DurationMS            int64                 `json:"duration_ms"`
	Pattern               []Step                `json:"pattern"`
}

type Step struct {
	AttackType ability.AttackType `json:"attack_type,omitempty"`
	Code       string             `json:"code"`
	Name       string             `json:"name"`
	Damage     int                `json:"damage"`
	DelayMS    int64              `json:"delay_ms"`
}

func RulesFor(level int, rank string) (Rules, error) {
	multiplier := map[string]int{"normal": 1, "strong": 2, "elite": 3}[rank]
	if level < 1 || level > 50 || multiplier == 0 {
		return Rules{}, ErrInvalidRules
	}
	base := (4 + 2*level) * multiplier
	normal := Step{AttackType: ability.Melee, Code: "npc_strike", Name: "Обычный удар", Damage: base, DelayMS: 2000}
	heavy := Step{AttackType: ability.Melee, Code: "npc_heavy_strike", Name: "Сильный удар", Damage: 2 * base, DelayMS: 3000}
	pattern := []Step{normal, normal, heavy}
	if rank == "strong" {
		pattern = []Step{normal, heavy}
	}
	if rank == "elite" {
		pattern = []Step{heavy, normal, heavy}
	}
	return Rules{Version: 4, HP: (48 + 12*level) * multiplier, ArmorRating: (level - 1) / 2,
		Secondary:  &attributes.Secondary{AccuracyPercent: 100, CriticalChance: 5, CriticalBonus: 50, DefenseChance: 5, ShieldChance: 5, AbsorptionPercent: 20},
		Experience: int64(5 * level * multiplier), Credits: int64(3 * level * multiplier),
		RespawnMS: 30000, DurationMS: MaxBattleMilliseconds, Pattern: pattern}, nil
}

func (r Rules) Validate() error {
	if (r.Version != 1 && r.Version != 2 && r.Version != 3 && r.Version != 4) || !ValidID(r.HP) || r.Defense < 0 || r.Defense > math.MaxInt32 ||
		r.ArmorRating < 0 || r.ArmorRating > math.MaxInt32 || (r.Version == 1 && r.ArmorRating != 0) || (r.Version >= 2 && r.Defense != 0) ||
		r.Experience <= 0 || r.Experience > math.MaxInt32 || r.Credits <= 0 || r.Credits > math.MaxInt32 ||
		r.RespawnMS < 1000 || r.RespawnMS > 3600000 || r.DurationMS < 1000 || r.DurationMS > MaxBattleMilliseconds ||
		len(r.Pattern) < 1 || len(r.Pattern) > 16 {
		return ErrInvalidRules
	}
	if (r.Version >= 3 && (r.Secondary == nil || r.Secondary.Validate() != nil)) || (r.Version < 3 && r.Secondary != nil) {
		return ErrInvalidRules
	}
	if !attributes.ValidAlacrityPercent(r.PlayerAlacrityPercent) || (r.Version < 4 && r.PlayerAlacrityPercent != 0) {
		return ErrInvalidRules
	}
	for _, step := range r.Pattern {
		if (r.Version == 4 && !step.AttackType.Valid()) || len(step.Code) == 0 || len(step.Code) > 64 || len(step.Name) == 0 || len(step.Name) > 300 || !ValidID(step.Damage) || step.DelayMS < 1000 || step.DelayMS > 60000 {
			return ErrInvalidRules
		}
	}
	return nil
}

// Damage preserves the original Version1 calculation for stored encounters.
// New encounters use the attributes package and separate Armor from Defense.
// It keeps intermediate arithmetic in int64 and bounds the persisted result.
// A non-damaging ability never acquires implicit damage from the attacker's stats.
func Damage(base, power, mastery, defense int) int {
	if base <= 0 {
		return 0
	}
	amount := int64(base) + int64(max(power, 0))/5 + int64(max(mastery, 0))/10
	amount = amount * 100 / (100 + int64(max(defense, 0)))
	return int(max(1, min(amount, math.MaxInt32)))
}
