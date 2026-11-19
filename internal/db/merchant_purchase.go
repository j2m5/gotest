package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/merchant"
	"gotest/internal/wallet"
)

// Purchase serializes against selection changes, combat and other wallet writes.
// A durable receipt is checked before mutable catalog/battle rules so a lost HTTP
// response can be retried without a second debit, even after an offer is disabled.
func (r *MerchantRepository) Purchase(ctx context.Context, actor character.Actor, in merchant.PurchaseInput) (*merchant.PurchaseResult, error) {
	if err := merchant.ValidatePurchase(ctx, actor, in); err != nil {
		return nil, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err = authenticateGameActor(ctx, tx, actor, true); err != nil {
		return nil, err
	}
	if err = requireSelectedCharacter(ctx, tx, actor, in.CharacterID); err != nil {
		return nil, err
	}
	var classID int
	err = tx.QueryRow(ctx, `SELECT class_id FROM characters WHERE id=$1 AND user_id=$2 FOR UPDATE`, in.CharacterID, actor.UserID).Scan(&classID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, character.ErrSelectionChanged
	}
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}

	result := &merchant.PurchaseResult{CharacterID: in.CharacterID}
	var savedOffer int
	err = tx.QueryRow(ctx, `SELECT p.id,p.offer_id,p.item_id,p.price_credits,e.balance_after
 FROM merchant_purchases p JOIN wallet_entries e ON e.id=p.wallet_entry_id
 WHERE p.character_id=$1 AND p.request_id=$2`, in.CharacterID, in.RequestID).
		Scan(&result.PurchaseID, &savedOffer, &result.ItemID, &result.PriceCredits, &result.BalanceAfter)
	if err == nil {
		if savedOffer != in.OfferID || result.PriceCredits != in.ExpectedPrice {
			return nil, merchant.ErrConflict
		}
		result.Replayed = true
		if err = tx.Commit(ctx); err != nil {
			return nil, err
		}
		return result, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	inBattle, err := characterInBattle(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	if inBattle {
		return nil, combat.ErrInBattle
	}
	var templateID int
	var name string
	// Shared row locks keep template, seller availability and price stable until
	// the debit/instance/receipt commit. The browser cannot choose a class or price.
	err = tx.QueryRow(ctx, `SELECT t.id,t.name,o.price_credits FROM merchant_offers o
 JOIN merchants m ON m.id=o.merchant_id JOIN item_templates t ON t.id=o.item_template_id
 WHERE o.id=$1 AND o.active AND m.active AND m.code=$2 AND t.class_id=$3
 FOR SHARE OF o,m,t`, in.OfferID, merchant.DefaultCode, classID).
		Scan(&templateID, &name, &result.PriceCredits)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrOfferUnavailable
	}
	if err != nil {
		return nil, err
	}
	if result.PriceCredits != in.ExpectedPrice {
		return nil, merchant.ErrPriceChanged
	}
	paid, err := NewWalletRepository(r.pool).ApplyInTx(ctx, tx, wallet.Operation{
		CharacterID: in.CharacterID, Currency: wallet.Credits, Amount: -result.PriceCredits,
		Source: "merchant_purchase", Key: in.RequestID, Description: "Покупка: " + name,
	})
	if err != nil {
		return nil, err
	}
	// This source is reserved for purchases. A ledger entry without its receipt
	// indicates inconsistent trusted data, never permission to issue a free item.
	if paid.Replayed {
		return nil, merchant.ErrConflict
	}
	result.BalanceAfter = paid.After
	if err = tx.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) VALUES($1,$2) RETURNING id`, in.CharacterID, templateID).Scan(&result.ItemID); err != nil {
		return nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO merchant_purchases(character_id,request_id,offer_id,item_id,wallet_entry_id,price_credits)
 VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, in.CharacterID, in.RequestID, in.OfferID, result.ItemID, paid.ID, result.PriceCredits).Scan(&result.PurchaseID); err != nil {
		return nil, err
	}
	// Sessions can expire while waiting for catalog or wallet locks.
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
