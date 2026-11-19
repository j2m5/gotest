// Package equipment owns changing a character's worn item instances.
package equipment

import (
	"context"
	"errors"
	"math"

	"gotest/internal/attributes"
	"gotest/internal/character"
	"gotest/internal/inventory"
)

var (
	ErrInvalidInput  = errors.New("equipment: invalid input")
	ErrItemNotFound  = errors.New("equipment: item not found")
	ErrChanged       = errors.New("equipment: changed")
	ErrIncompatible  = errors.New("equipment: incompatible item")
	ErrLevelRequired = errors.New("equipment: level required")
	ErrOverflow      = errors.New("equipment: attribute overflow")
)

type Slot struct {
	Code         string          `json:"code"`
	Name         string          `json:"name"`
	TemplateSlot string          `json:"template_slot"`
	Item         *inventory.Item `json:"item"`
}
type View struct {
	CharacterID int                `json:"character_id"`
	Revision    int64              `json:"revision,string"`
	Slots       []Slot             `json:"slots"`
	Attributes  attributes.Summary `json:"attributes"`
}
type Change struct {
	CharacterID      int
	Slot             string
	ItemID           *int64
	ExpectedRevision int64
}

func SlotKind(slot string) string {
	switch slot {
	case "head", "chest", "wrists", "hands", "waist", "legs", "feet", "main_hand", "off_hand", "ear":
		return slot
	case "implant_1", "implant_2":
		return "implant"
	case "relic_1", "relic_2":
		return "relic"
	default:
		return ""
	}
}
func validateActor(ctx context.Context, actor character.Actor, id int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if actor.UserID <= 0 || int64(actor.UserID) > math.MaxInt32 || actor.SessionHash == "" {
		return character.ErrUnauthenticated
	}
	if id <= 0 || int64(id) > math.MaxInt32 {
		return ErrInvalidInput
	}
	return nil
}
func ValidateChange(ctx context.Context, actor character.Actor, in Change) error {
	if err := validateActor(ctx, actor, in.CharacterID); err != nil {
		return err
	}
	if SlotKind(in.Slot) == "" || in.ExpectedRevision < 0 || (in.ItemID != nil && *in.ItemID <= 0) {
		return ErrInvalidInput
	}
	return nil
}

type Repository interface {
	View(context.Context, character.Actor, int) (*View, error)
	Change(context.Context, character.Actor, Change) (*View, error)
}
type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }
func (s *Service) View(ctx context.Context, actor character.Actor, id int) (*View, error) {
	if err := validateActor(ctx, actor, id); err != nil {
		return nil, err
	}
	return s.repository.View(ctx, actor, id)
}
func (s *Service) Change(ctx context.Context, actor character.Actor, in Change) (*View, error) {
	if err := ValidateChange(ctx, actor, in); err != nil {
		return nil, err
	}
	return s.repository.Change(ctx, actor, in)
}
