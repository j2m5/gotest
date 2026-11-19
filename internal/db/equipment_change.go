package db

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"gotest/internal/attributes"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/equipment"
	"math"
)

func (r *EquipmentRepository) Change(ctx context.Context, actor character.Actor, in equipment.Change) (*equipment.View, error) {
	if err := equipment.ValidateChange(ctx, actor, in); err != nil {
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
	var classID, level int
	var revision int64
	err = tx.QueryRow(ctx, `SELECT class_id,level,equipment_revision FROM characters WHERE id=$1 AND user_id=$2 FOR UPDATE`, in.CharacterID, actor.UserID).Scan(&classID, &level, &revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, character.ErrSelectionChanged
	}
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	var previous *int64
	err = tx.QueryRow(ctx, `SELECT item_id FROM character_equipment WHERE character_id=$1 AND slot_code=$2`, in.CharacterID, in.Slot).Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	same := (previous == nil && in.ItemID == nil) || (previous != nil && in.ItemID != nil && *previous == *in.ItemID)
	if !same {
		if revision != in.ExpectedRevision {
			return nil, equipment.ErrChanged
		}
		if revision == math.MaxInt64 {
			return nil, equipment.ErrOverflow
		}
		inBattle, err := characterInBattle(ctx, tx, in.CharacterID)
		if err != nil {
			return nil, err
		}
		if inBattle {
			return nil, combat.ErrInBattle
		}
		if in.ItemID != nil {
			var itemClass, itemLevel int
			var itemSlot string
			err = tx.QueryRow(ctx, `SELECT t.class_id,t.required_level,t.slot FROM character_items i JOIN item_templates t ON t.id=i.item_template_id
 WHERE i.id=$1 AND i.character_id=$2 AND i.sold_at IS NULL FOR SHARE OF i,t`, *in.ItemID, in.CharacterID).Scan(&itemClass, &itemLevel, &itemSlot)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, equipment.ErrItemNotFound
			}
			if err != nil {
				return nil, err
			}
			if itemClass != classID || itemSlot != equipment.SlotKind(in.Slot) {
				return nil, equipment.ErrIncompatible
			}
			if level < itemLevel {
				return nil, equipment.ErrLevelRequired
			}
			var alreadyWorn bool
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM character_equipment WHERE item_id=$1)`, *in.ItemID).Scan(&alreadyWorn); err != nil {
				return nil, err
			}
			if alreadyWorn {
				return nil, equipment.ErrIncompatible
			}
		}
		old, err := lockCharacterResources(ctx, tx, in.CharacterID)
		if err != nil {
			return nil, err
		}
		if in.ItemID == nil {
			_, err = tx.Exec(ctx, `DELETE FROM character_equipment WHERE character_id=$1 AND slot_code=$2`, in.CharacterID, in.Slot)
		} else {
			_, err = tx.Exec(ctx, `INSERT INTO character_equipment(character_id,slot_code,item_id) VALUES($1,$2,$3)
 ON CONFLICT(character_id,slot_code) DO UPDATE SET item_id=EXCLUDED.item_id`, in.CharacterID, in.Slot, *in.ItemID)
		}
		if err != nil {
			return nil, err
		}
		stats, err := characterAttributes(ctx, tx, in.CharacterID)
		if errors.Is(err, attributes.ErrInvalidStats) {
			return nil, equipment.ErrOverflow
		}
		if err != nil {
			return nil, err
		}
		at, err := resourceClock(ctx, tx)
		if err != nil {
			return nil, err
		}
		next, err := character.ResizeHealth(old, stats.HP, at)
		if err != nil {
			return nil, err
		}
		resourceChange := 0
		if old.Health != next.Health {
			resourceChange = 1
		}
		_, err = tx.Exec(ctx, `UPDATE characters SET hp=$2,hp_current=$3,hp_regen_remainder=$4,hp_updated_at=$5,
 equipment_hp_bonus=$6,equipment_revision=equipment_revision+1,resources_revision=resources_revision+$7 WHERE id=$1`,
			in.CharacterID, next.Health.Maximum, next.Health.Current, next.Health.Remainder, next.Health.UpdatedAt, stats.HealthBonus, resourceChange)
		if err != nil {
			return nil, err
		}
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	result, err := equipmentView(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	if !same && r.notify != nil {
		r.notify(in.CharacterID)
	}
	return result, nil
}
