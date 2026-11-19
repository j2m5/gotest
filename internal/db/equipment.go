package db

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/character"
	"gotest/internal/equipment"
	"gotest/internal/inventory"
)

type EquipmentRepository struct {
	pool   *pgxpool.Pool
	notify func(int)
}

func NewEquipmentRepository(pool *pgxpool.Pool) *EquipmentRepository {
	return &EquipmentRepository{pool: pool}
}
func (r *EquipmentRepository) WithNotifications(notify func(int)) *EquipmentRepository {
	r.notify = notify
	return r
}

var _ equipment.Repository = (*EquipmentRepository)(nil)

func (r *EquipmentRepository) View(ctx context.Context, actor character.Actor, expected int) (*equipment.View, error) {
	tx, err := gameReadTransaction(ctx, r.pool, actor, expected)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	result, err := equipmentView(ctx, tx, expected)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func equipmentView(ctx context.Context, tx pgx.Tx, id int) (*equipment.View, error) {
	result := &equipment.View{CharacterID: id, Slots: []equipment.Slot{}}
	if err := tx.QueryRow(ctx, `SELECT equipment_revision FROM characters WHERE id=$1`, id).Scan(&result.Revision); err != nil {
		return nil, err
	}
	var err error
	result.Attributes, err = characterAttributes(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT code,name,template_slot FROM equipment_slots ORDER BY sort_order`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var slot equipment.Slot
		if err = rows.Scan(&slot.Code, &slot.Name, &slot.TemplateSlot); err != nil {
			rows.Close()
			return nil, err
		}
		result.Slots = append(result.Slots, slot)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT e.slot_code,i.id,i.created_at,`+itemColumns+` FROM character_equipment e
 JOIN character_items i ON i.id=e.item_id JOIN item_templates t ON t.id=i.item_template_id WHERE e.character_id=$1`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var owned inventory.Item
		if err = rows.Scan(append([]any{&code, &owned.ID, &owned.CreatedAt}, itemScanDestinations(&owned.Template)...)...); err != nil {
			rows.Close()
			return nil, err
		}
		owned.EquippedSlot = &code
		for i := range result.Slots {
			if result.Slots[i].Code == code {
				result.Slots[i].Item = &owned
				break
			}
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
