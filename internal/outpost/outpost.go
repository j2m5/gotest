// Package outpost describes shared fortifications and the player actions on them.
package outpost

import (
	"context"
	"errors"

	"gotest/internal/character"
	"gotest/internal/world"
)

var (
	ErrInvalidInput = errors.New("outpost: invalid command")
	ErrUnavailable  = errors.New("outpost: front unavailable")
	ErrCooldown     = errors.New("outpost: attack on cooldown")
)

type Outpost struct {
	ID                int            `json:"id"`
	LocationID        int            `json:"location_id"`
	Name              string         `json:"name"`
	Difficulty        string         `json:"difficulty"`
	Owner             *world.Faction `json:"owner"`
	HP                int            `json:"hp"`
	MaxHP             int            `json:"max_hp"`
	GuardsLeft        int            `json:"guards_left"`
	GuardCount        int            `json:"guard_count"`
	CaptureExperience int            `json:"capture_experience"`
	CaptureCredits    int            `json:"capture_credits"`
	CanAttack         bool           `json:"can_attack"`
	AssaultKey        string         `json:"assault_key"`
}

type Catalog struct {
	PlanetID int       `json:"planet_id"`
	Outposts []Outpost `json:"outposts"`
}

type StrikeInput struct {
	CharacterID int    `json:"character_id"`
	OutpostID   int    `json:"outpost_id"`
	AssaultKey  string `json:"assault_key"`
	Key         string `json:"request_key"`
}

type StrikeResult struct {
	Damage       int                  `json:"damage"`
	ReturnDamage int                  `json:"return_damage"`
	HP           int                  `json:"hp"`
	Captured     bool                 `json:"captured"`
	Replayed     bool                 `json:"replayed"`
	Character    *character.Character `json:"character"`
}

type Repository interface {
	List(context.Context, character.Actor, int, int) (*Catalog, error)
	Strike(context.Context, character.Actor, StrikeInput) (*StrikeResult, error)
}
