package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
	"gotest/internal/loot"
)

// planBattleLoot freezes the hidden outcome once, in the start transaction.
// A separate domain/sequence keeps it independent of actions during the fight.
func planBattleLoot(ctx context.Context, tx pgx.Tx, b *combat.Battle, seed [32]byte) error {
	var placementID, classID int
	if err := tx.QueryRow(ctx, `SELECT s.location_npc_id,c.class_id FROM npc_spawns s
 CROSS JOIN characters c WHERE s.id=$1 AND c.id=$2`, b.NPC.SpawnID, b.CharacterID).Scan(&placementID, &classID); err != nil {
		return err
	}
	table, err := lootForNPC(ctx, tx, placementID, classID, &b.NPC.Level)
	if err != nil {
		return err
	}
	chosen, err := loot.Select(table, combat.Roll(seed, 0, "loot/drop"), combat.Roll(seed, 0, "loot/item"))
	if err != nil {
		return err
	}
	var templateID *int
	if chosen != nil {
		templateID = &chosen.ID
	}
	_, err = tx.Exec(ctx, `INSERT INTO battle_loot_rolls(battle_id,item_template_id,created_at) VALUES($1,$2,$3)`, b.ID, templateID, b.CreatedAt)
	return err
}

// awardBattleLoot runs only on the locked active -> won transition. Receipt,
// inventory item, XP, wallet, battle and final event share the same transaction.
func awardBattleLoot(ctx context.Context, tx pgx.Tx, b *combat.Battle) (*loot.Reward, error) {
	var reward loot.Reward
	err := tx.QueryRow(ctx, `SELECT `+itemColumns+` FROM battle_loot_rolls p
 JOIN item_templates t ON t.id=p.item_template_id WHERE p.battle_id=$1 FOR SHARE OF t`, b.ID).
		Scan(itemScanDestinations(&reward.Template)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} // Legacy encounter or no drop.
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id,created_at,updated_at)
 VALUES($1,$2,$3,$3) RETURNING id`, b.CharacterID, reward.Template.ID, b.EndedAt).Scan(&reward.ItemID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO battle_item_rewards(battle_id,character_id,item_id,created_at)
 VALUES($1,$2,$3,$4)`, b.ID, b.CharacterID, reward.ItemID, b.EndedAt)
	if err != nil {
		return nil, err
	}
	return &reward, nil
}
