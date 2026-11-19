package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/character"
	"gotest/internal/merchant"
)

type MerchantRepository struct{ pool *pgxpool.Pool }

func NewMerchantRepository(pool *pgxpool.Pool) *MerchantRepository {
	return &MerchantRepository{pool: pool}
}

var _ merchant.Repository = (*MerchantRepository)(nil)

func (r *MerchantRepository) Catalog(ctx context.Context, actor character.Actor, expected int) (*merchant.Catalog, error) {
	tx, err := gameReadTransaction(ctx, r.pool, actor, expected)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	result := &merchant.Catalog{CharacterID: expected, Offers: []merchant.Offer{}}
	m := &result.Merchant
	err = tx.QueryRow(ctx, `SELECT id,code,name,description,image FROM merchants WHERE code=$1 AND active`, merchant.DefaultCode).Scan(&m.ID, &m.Code, &m.Name, &m.Description, &m.Image)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT o.id,o.price_credits,`+itemColumns+` FROM merchant_offers o
 JOIN item_templates t ON t.id=o.item_template_id JOIN characters c ON c.class_id=t.class_id
 WHERE o.merchant_id=$1 AND o.active AND c.id=$2 ORDER BY t.required_level,t.code`, m.ID, expected)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var offer merchant.Offer
		if err = rows.Scan(append([]any{&offer.ID, &offer.PriceCredits}, itemScanDestinations(&offer.Template)...)...); err != nil {
			rows.Close()
			return nil, err
		}
		result.Offers = append(result.Offers, offer)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
