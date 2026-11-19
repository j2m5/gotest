// Package merchant owns catalog offers and purchases of predefined equipment.
package merchant

import (
	"context"
	"errors"
	"math"
	"regexp"

	"gotest/internal/character"
	"gotest/internal/item"
)

var (
	ErrInvalidInput     = errors.New("merchant: invalid input")
	ErrUnavailable      = errors.New("merchant: unavailable")
	ErrOfferUnavailable = errors.New("merchant: offer unavailable")
	ErrPriceChanged     = errors.New("merchant: price changed")
	ErrConflict         = errors.New("merchant: request conflict")
	ErrItemUnavailable  = errors.New("merchant: sale item unavailable")
	ErrItemEquipped     = errors.New("merchant: sale item equipped")
	ErrSaleConflict     = errors.New("merchant: sale request conflict")
	requestPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$`)
)

const DefaultCode = "equipment"

type Merchant struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Image       string `json:"image"`
}
type Offer struct {
	ID           int           `json:"id"`
	Template     item.Template `json:"template"`
	PriceCredits int64         `json:"price_credits,string"`
}
type Catalog struct {
	CharacterID int      `json:"character_id"`
	Merchant    Merchant `json:"merchant"`
	Offers      []Offer  `json:"offers"`
}
type PurchaseInput struct {
	CharacterID   int
	OfferID       int
	ExpectedPrice int64
	RequestID     string
}
type PurchaseResult struct {
	PurchaseID   int64 `json:"purchase_id,string"`
	CharacterID  int   `json:"character_id"`
	ItemID       int64 `json:"item_id,string"`
	PriceCredits int64 `json:"price_credits,string"`
	BalanceAfter int64 `json:"balance_after,string"`
	Replayed     bool  `json:"replayed"`
}
type Repository interface {
	Catalog(context.Context, character.Actor, int) (*Catalog, error)
	Purchase(context.Context, character.Actor, PurchaseInput) (*PurchaseResult, error)
	Sell(context.Context, character.Actor, SaleInput) (*SaleResult, error)
}
type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func validateActor(ctx context.Context, actor character.Actor, characterID int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if actor.UserID <= 0 || int64(actor.UserID) > math.MaxInt32 || actor.SessionHash == "" {
		return character.ErrUnauthenticated
	}
	if characterID <= 0 || int64(characterID) > math.MaxInt32 {
		return ErrInvalidInput
	}
	return nil
}
func ValidatePurchase(ctx context.Context, actor character.Actor, in PurchaseInput) error {
	if err := validateActor(ctx, actor, in.CharacterID); err != nil {
		return err
	}
	if in.OfferID <= 0 || int64(in.OfferID) > math.MaxInt32 || in.ExpectedPrice <= 0 || !requestPattern.MatchString(in.RequestID) {
		return ErrInvalidInput
	}
	return nil
}
func (s *Service) Catalog(ctx context.Context, actor character.Actor, characterID int) (*Catalog, error) {
	if err := validateActor(ctx, actor, characterID); err != nil {
		return nil, err
	}
	return s.repository.Catalog(ctx, actor, characterID)
}
func (s *Service) Purchase(ctx context.Context, actor character.Actor, in PurchaseInput) (*PurchaseResult, error) {
	if err := ValidatePurchase(ctx, actor, in); err != nil {
		return nil, err
	}
	return s.repository.Purchase(ctx, actor, in)
}
