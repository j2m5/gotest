package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
)

// Credit belongs to the same transaction as the normal victory rewards. The
// battle lock already serializes retries; the planet then order locks serialize
// different players and competing factions without trusting a pre-lock count.
func creditMajorOrderVictory(ctx context.Context, tx pgx.Tx, b *combat.Battle) error {
	var orderID, planetID int
	err := tx.QueryRow(ctx, `SELECT o.id,o.planet_id FROM battles b
 JOIN LATERAL (SELECT * FROM major_orders WHERE faction_id=b.faction_id
   AND starts_at<=$2 ORDER BY starts_at DESC,id DESC LIMIT 1) o ON true
 JOIN planets p ON p.id=o.planet_id
 WHERE b.id=$1 AND o.completed_at IS NULL AND b.location_id=o.location_id
   AND b.created_at>=o.starts_at AND $2<o.ends_at
   AND p.core_faction_id IS NULL AND p.controlling_faction_id IS NULL`, b.ID, b.EndedAt).
		Scan(&orderID, &planetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// Start takes its definitive planet share lock after the spawn lock, in the
	// same order as this path. No planet/order locks are taken for unrelated wins.
	var core, owner *int
	err = tx.QueryRow(ctx, `SELECT core_faction_id,controlling_faction_id FROM planets WHERE id=$1 FOR NO KEY UPDATE`, planetID).Scan(&core, &owner)
	if err != nil {
		return err
	}
	if core != nil || owner != nil {
		return nil
	}
	var factionID, required int
	err = tx.QueryRow(ctx, `SELECT o.faction_id,o.required_victories FROM major_orders o
 JOIN battles b ON b.id=$2 WHERE o.id=$1 AND o.completed_at IS NULL
   AND b.faction_id=o.faction_id AND b.location_id=o.location_id
   AND b.created_at>=o.starts_at AND o.starts_at<=$3 AND $3<o.ends_at
   AND o.id=(SELECT id FROM major_orders WHERE faction_id=b.faction_id
     AND starts_at<=$3 ORDER BY starts_at DESC,id DESC LIMIT 1)
 FOR UPDATE OF o`, orderID, b.ID, b.EndedAt).Scan(&factionID, &required)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	inserted, err := tx.Exec(ctx, `INSERT INTO major_order_victories(battle_id,major_order_id,created_at)
 SELECT $1,$2,$3 FROM battles b WHERE b.id=$1
   AND $2=(SELECT id FROM major_orders WHERE faction_id=b.faction_id
     AND starts_at<=$3 ORDER BY starts_at DESC,id DESC LIMIT 1)
 ON CONFLICT (battle_id) DO NOTHING`, b.ID, orderID, b.EndedAt)
	if err != nil || inserted.RowsAffected() == 0 {
		return err
	}
	// A separate statement after the locks sees receipts committed by a previous
	// contender under READ COMMITTED, as well as this transaction's new receipt.
	var count int
	err = tx.QueryRow(ctx, `SELECT count(*) FROM major_order_victories WHERE major_order_id=$1`, orderID).Scan(&count)
	if err != nil || count < required {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE planets SET controlling_faction_id=$2 WHERE id=$1`, planetID, factionID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE major_orders SET completed_at=(SELECT max(created_at) FROM major_order_victories WHERE major_order_id=$1) WHERE id=$1 AND completed_at IS NULL`, orderID)
	return err
}
