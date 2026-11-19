package db

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/character"
	"gotest/internal/inventory"
)

type InventoryRepository struct{ pool *pgxpool.Pool }

func NewInventoryRepository(pool *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{pool: pool}
}

var _ inventory.Repository = (*InventoryRepository)(nil)

func (r *InventoryRepository) List(ctx context.Context, actor character.Actor, expected int, before int64) (*inventory.List, error) {
	tx, err := gameReadTransaction(ctx, r.pool, actor, expected)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	result := &inventory.List{CharacterID: expected, Items: []inventory.Item{}}
	rows, err := tx.Query(ctx, `SELECT i.id,i.created_at,e.slot_code,
 CASE WHEN e.item_id IS NULL THEN COALESCE(p.price_credits,0) ELSE 0 END,`+itemColumns+` FROM character_items i JOIN item_templates t ON t.id=i.item_template_id
 LEFT JOIN character_equipment e ON e.item_id=i.id
 LEFT JOIN merchant_buy_prices p ON p.item_template_id=t.id AND p.active
 AND p.merchant_id=(SELECT id FROM merchants WHERE code='equipment' AND active)
 WHERE i.character_id=$1 AND i.sold_at IS NULL AND ($2::BIGINT=0 OR i.id<$2) ORDER BY i.id DESC LIMIT $3`, expected, before, inventory.PageSize+1)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var entry inventory.Item
		if err = rows.Scan(append([]any{&entry.ID, &entry.CreatedAt, &entry.EquippedSlot, &entry.SellPriceCredits}, itemScanDestinations(&entry.Template)...)...); err != nil {
			rows.Close()
			return nil, err
		}
		result.Items = append(result.Items, entry)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(result.Items) > inventory.PageSize {
		result.Items = result.Items[:inventory.PageSize]
		cursor := strconv.FormatInt(result.Items[inventory.PageSize-1].ID, 10)
		result.NextCursor = &cursor
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
