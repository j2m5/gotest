package merchant

import (
	"context"

	"gotest/internal/character"
)

type SaleInput struct {
	CharacterID   int
	ItemID        int64
	ExpectedPrice int64
	RequestID     string
}

type SaleResult struct {
	SaleID       int64 `json:"sale_id,string"`
	CharacterID  int   `json:"character_id"`
	ItemID       int64 `json:"item_id,string"`
	PriceCredits int64 `json:"price_credits,string"`
	BalanceAfter int64 `json:"balance_after,string"`
	Replayed     bool  `json:"replayed"`
}

func ValidateSale(ctx context.Context, actor character.Actor, in SaleInput) error {
	if err := validateActor(ctx, actor, in.CharacterID); err != nil {
		return err
	}
	if in.ItemID <= 0 || in.ExpectedPrice <= 0 || !requestPattern.MatchString(in.RequestID) {
		return ErrInvalidInput
	}
	return nil
}

func (s *Service) Sell(ctx context.Context, actor character.Actor, in SaleInput) (*SaleResult, error) {
	if err := ValidateSale(ctx, actor, in); err != nil {
		return nil, err
	}
	return s.repository.Sell(ctx, actor, in)
}
