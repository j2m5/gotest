package world

import (
	"context"
	"errors"
	"gotest/internal/character"
	"time"
)

var (
	ErrInvalidInput         = errors.New("world: invalid input")
	ErrCharacterRequired    = character.ErrSelectionRequired
	ErrCharacterChanged     = character.ErrSelectionChanged
	ErrPositionChanged      = errors.New("world: location changed")
	ErrNotFound             = errors.New("world: planet not found")
	ErrAccessDenied         = errors.New("world: travel not permitted")
	ErrLocationsUnavailable = errors.New("world: no locations available")
)

type Location struct {
	ID               int    `json:"id"`
	PlanetID         int    `json:"planet_id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Position         int    `json:"position"`
	RecommendedLevel int    `json:"recommended_level"`
}
type Position struct {
	CharacterID int      `json:"character_id"`
	Location    Location `json:"location"`
	Planet      Planet   `json:"planet"`
}
type Destination struct {
	PlanetID  int    `json:"planet_id"`
	CanTravel bool   `json:"can_travel"`
	Reason    string `json:"reason"`
}
type Navigation struct {
	Position       Position      `json:"position"`
	Destinations   []Destination `json:"destinations"`
	ReturnRequired bool          `json:"return_required"`
	MajorOrder     *MajorOrder   `json:"major_order,omitempty"`
	Invasion       *Invasion     `json:"invasion,omitempty"`
}

type Invasion struct {
	Code             string    `json:"code"`
	Title            string    `json:"title"`
	PlanetID         int       `json:"planet_id"`
	PlanetName       string    `json:"planet_name"`
	LocationID       int       `json:"location_id"`
	LocationName     string    `json:"location_name"`
	Attacker         Faction   `json:"attacker"`
	Defender         Faction   `json:"defender"`
	Role             string    `json:"role"`
	TargetName       string    `json:"target_name"`
	Progress         float64   `json:"progress"`
	CombatProgress   int       `json:"combat_progress"`
	OutpostProgress  float64   `json:"outpost_progress"`
	OutpostsHeld     int       `json:"outposts_held"`
	OutpostsTotal    int       `json:"outposts_total"`
	RequiredProgress int       `json:"required_progress"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	Status           string    `json:"status"`
}

type MajorOrder struct {
	Code              string    `json:"code"`
	Title             string    `json:"title"`
	PlanetID          int       `json:"planet_id"`
	PlanetName        string    `json:"planet_name"`
	LocationID        int       `json:"location_id"`
	LocationName      string    `json:"location_name"`
	RequiredVictories int       `json:"required_victories"`
	Victories         int       `json:"victories"`
	StartsAt          time.Time `json:"starts_at"`
	EndsAt            time.Time `json:"ends_at"`
	Status            string    `json:"status"`
}
type TravelInput struct {
	CharacterID    int `json:"character_id"`
	PlanetID       int `json:"planet_id"`
	FromLocationID int `json:"from_location_id"`
}
type TravelResult struct {
	Position     Position `json:"position"`
	ReturnedHome bool     `json:"returned_home"`
}

// Access preserves the ordinary ownership policy for callers without an order.
func Access(factionID int, planet Planet, hasLocations bool) Destination {
	d := Destination{PlanetID: planet.ID, Reason: "invasion_required"}
	if planet.CoreFaction != nil {
		d.Reason = "raid_required"
	}
	if planet.ControllingFaction != nil && planet.ControllingFaction.ID == factionID {
		d.Reason = "locations_unavailable"
		if hasLocations {
			d.CanTravel = true
			d.Reason = "available"
		}
	}
	return d
}

// AccessWithMajorOrder accepts the current order selected for the character's
// faction. Orders grant visits only to unclaimed noncore worlds with content.
func AccessWithMajorOrder(factionID int, planet Planet, hasLocations bool, order *MajorOrder) Destination {
	d := Access(factionID, planet, hasLocations)
	if planet.CoreFaction != nil || planet.ControllingFaction != nil || order == nil || order.Status != "active" || order.PlanetID != planet.ID {
		return d
	}
	d.Reason = "locations_unavailable"
	if hasLocations {
		d.CanTravel = true
		d.Reason = "major_order"
	}
	return d
}

// Invasions grant their attacker access while the target remains occupied by
// the defender. Ownership and core protection still govern every other world.
func AccessWithOperations(factionID int, planet Planet, hasLocations bool, order *MajorOrder, invasion *Invasion) Destination {
	d := AccessWithMajorOrder(factionID, planet, hasLocations, order)
	if d.CanTravel || planet.CoreFaction != nil || invasion == nil || invasion.Status != "active" ||
		invasion.PlanetID != planet.ID || invasion.Attacker.ID != factionID ||
		planet.ControllingFaction == nil || planet.ControllingFaction.ID != invasion.Defender.ID {
		return d
	}
	d.Reason = "locations_unavailable"
	if hasLocations {
		d.CanTravel = true
		d.Reason = "invasion"
	}
	return d
}

func validID(id int) bool { return id > 0 && int64(id) <= 1<<31-1 }
func checkActor(ctx context.Context, a character.Actor) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validID(a.UserID) || a.SessionHash == "" {
		return character.ErrUnauthenticated
	}
	return nil
}
func (s *Service) Navigation(ctx context.Context, a character.Actor, id int) (*Navigation, error) {
	if err := checkActor(ctx, a); err != nil {
		return nil, err
	}
	if !validID(id) {
		return nil, ErrInvalidInput
	}
	return s.repository.Navigation(ctx, a, id)
}
func (s *Service) Travel(ctx context.Context, a character.Actor, input TravelInput) (*TravelResult, error) {
	if err := checkActor(ctx, a); err != nil {
		return nil, err
	}
	if !validID(input.CharacterID) || !validID(input.PlanetID) || !validID(input.FromLocationID) {
		return nil, ErrInvalidInput
	}
	return s.repository.Travel(ctx, a, input)
}
