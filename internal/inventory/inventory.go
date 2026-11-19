// Package inventory describes character-owned item instances.
package inventory

import (
	"context"
	"errors"
	"math"
	"time"

	"gotest/internal/character"
	"gotest/internal/item"
)

var ErrInvalidInput = errors.New("inventory: invalid input")

const PageSize = 20

type Item struct {
	ID               int64         `json:"id,string"`
	Template         item.Template `json:"template"`
	CreatedAt        time.Time     `json:"created_at"`
	EquippedSlot     *string       `json:"equipped_slot"`
	SellPriceCredits int64         `json:"sell_price_credits,string"`
}
type List struct {
	CharacterID int     `json:"character_id"`
	Items       []Item  `json:"items"`
	NextCursor  *string `json:"next_cursor"`
}
type Repository interface {
	List(context.Context, character.Actor, int, int64) (*List, error)
}
type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }
func (s *Service) List(ctx context.Context, actor character.Actor, characterID int, before int64) (*List, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if actor.UserID <= 0 || int64(actor.UserID) > math.MaxInt32 || actor.SessionHash == "" {
		return nil, character.ErrUnauthenticated
	}
	if characterID <= 0 || int64(characterID) > math.MaxInt32 || before < 0 {
		return nil, ErrInvalidInput
	}
	return s.repository.List(ctx, actor, characterID, before)
}
