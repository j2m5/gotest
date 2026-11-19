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

// Sell retains the instance and its origin receipts. The character lock orders
// it against purchases, equipment changes, combat and other credit operations.
func (r *MerchantRepository) Sell(ctx context.Context, actor character.Actor, in merchant.SaleInput) (*merchant.SaleResult, error) {
	if err := merchant.ValidateSale(ctx, actor, in); err != nil {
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
	var id int
	err = tx.QueryRow(ctx, `SELECT id FROM characters WHERE id=$1 AND user_id=$2 FOR UPDATE`, in.CharacterID, actor.UserID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, character.ErrSelectionChanged
	}
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	result := &merchant.SaleResult{CharacterID: in.CharacterID}
	err = tx.QueryRow(ctx, `SELECT s.id,s.item_id,s.price_credits,e.balance_after FROM merchant_sales s
 JOIN wallet_entries e ON e.id=s.wallet_entry_id WHERE s.character_id=$1 AND s.request_id=$2`, in.CharacterID, in.RequestID).
		Scan(&result.SaleID, &result.ItemID, &result.PriceCredits, &result.BalanceAfter)
	if err == nil {
		if result.ItemID != in.ItemID || result.PriceCredits != in.ExpectedPrice {
			return nil, merchant.ErrSaleConflict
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
	err = tx.QueryRow(ctx, `SELECT item_template_id FROM character_items
 WHERE id=$1 AND character_id=$2 AND sold_at IS NULL FOR UPDATE`, in.ItemID, in.CharacterID).Scan(&templateID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrItemUnavailable
	}
	if err != nil {
		return nil, err
	}
	var worn bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM character_equipment WHERE item_id=$1)`, in.ItemID).Scan(&worn); err != nil {
		return nil, err
	}
	if worn {
		return nil, merchant.ErrItemEquipped
	}
	var merchantID int
	err = tx.QueryRow(ctx, `SELECT id FROM merchants WHERE code=$1 AND active FOR SHARE`, merchant.DefaultCode).Scan(&merchantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	var name string
	err = tx.QueryRow(ctx, `SELECT p.price_credits,t.name FROM merchant_buy_prices p JOIN item_templates t ON t.id=p.item_template_id
 WHERE p.merchant_id=$1 AND p.item_template_id=$2 AND p.active FOR SHARE OF p,t`, merchantID, templateID).Scan(&result.PriceCredits, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrItemUnavailable
	}
	if err != nil {
		return nil, err
	}
	if result.PriceCredits != in.ExpectedPrice {
		return nil, merchant.ErrPriceChanged
	}
	credited, err := NewWalletRepository(r.pool).ApplyInTx(ctx, tx, wallet.Operation{CharacterID: in.CharacterID, Currency: wallet.Credits,
		Amount: result.PriceCredits, Source: "merchant_sale", Key: in.RequestID, Description: "Продажа: " + name})
	if err != nil {
		return nil, err
	}
	if credited.Replayed {
		return nil, merchant.ErrSaleConflict
	}
	result.ItemID, result.BalanceAfter = in.ItemID, credited.After
	at, err := resourceClock(ctx, tx)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `UPDATE character_items SET sold_at=$2 WHERE id=$1`, in.ItemID, at); err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO merchant_sales(character_id,request_id,merchant_id,item_id,wallet_entry_id,price_credits,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`, in.CharacterID, in.RequestID, merchantID, in.ItemID, credited.ID, result.PriceCredits, at).Scan(&result.SaleID)
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
