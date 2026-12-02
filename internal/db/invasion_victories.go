package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
)

// The immutable battle snapshot decides credit, never the character's current
// faction or the spawn's current placement. Ordinary rewards are independent.
func creditInvasionVictory(ctx context.Context, tx pgx.Tx, b *combat.Battle) error {
	var invasionID, planetID int
	err := tx.QueryRow(ctx, `SELECT i.id,i.planet_id FROM battles b
 JOIN LATERAL (SELECT * FROM planet_invasions WHERE (attacker_faction_id=b.faction_id OR defender_faction_id=b.faction_id)
   AND starts_at<=$2 ORDER BY starts_at DESC,id DESC LIMIT 1) i ON true
 WHERE b.id=$1 AND i.captured_at IS NULL AND b.location_id=i.location_id
   AND b.created_at>=i.starts_at AND b.created_at>=i.created_at AND $2<i.ends_at
   AND b.invasion_target_id=CASE WHEN b.faction_id=i.attacker_faction_id THEN i.attacker_target_id ELSE i.defender_target_id END`, b.ID, b.EndedAt).Scan(&invasionID, &planetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var owner, core *int
	if err = tx.QueryRow(ctx, `SELECT controlling_faction_id,core_faction_id FROM planets WHERE id=$1 FOR NO KEY UPDATE`, planetID).Scan(&owner, &core); err != nil {
		return err
	}
	var attacker, defender, progress, required int
	var attacking bool
	err = tx.QueryRow(ctx, `SELECT i.attacker_faction_id,i.defender_faction_id,i.progress,i.required_progress,b.faction_id=i.attacker_faction_id
 FROM planet_invasions i JOIN battles b ON b.id=$2 WHERE i.id=$1 AND i.captured_at IS NULL
   AND b.location_id=i.location_id AND b.created_at>=i.starts_at AND b.created_at>=i.created_at
   AND i.starts_at<=$3 AND $3<i.ends_at
   AND b.invasion_target_id=CASE WHEN b.faction_id=i.attacker_faction_id THEN i.attacker_target_id ELSE i.defender_target_id END
   AND i.id=(SELECT id FROM planet_invasions WHERE (attacker_faction_id=b.faction_id OR defender_faction_id=b.faction_id)
     AND starts_at<=$3 ORDER BY starts_at DESC,id DESC LIMIT 1)
 FOR UPDATE OF i`, invasionID, b.ID, b.EndedAt).Scan(&attacker, &defender, &progress, &required, &attacking)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if core != nil || owner == nil || *owner != defender {
		return nil
	}
	if attacking {
		progress++
	} else if progress > 0 {
		progress--
	}
	inserted, err := tx.Exec(ctx, `INSERT INTO invasion_victories(battle_id,invasion_id,progress_after,created_at)
 VALUES($1,$2,$3,$4) ON CONFLICT(battle_id) DO NOTHING`, b.ID, invasionID, progress, b.EndedAt)
	if err != nil || inserted.RowsAffected() == 0 {
		return err
	}
	var weighted bool
	if err = tx.QueryRow(ctx, `SELECT to_regprocedure('settle_invasion_score(integer,timestamp with time zone)') IS NOT NULL`).Scan(&weighted); err != nil {
		return err
	}
	if weighted {
		if _, err = tx.Exec(ctx, `UPDATE planet_invasions SET progress=$2 WHERE id=$1`, invasionID, progress); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `SELECT settle_invasion_score($1,$2)`, invasionID, b.EndedAt)
		return err
	}
	// Historical migration tests still exercise the combat-only schema.
	if progress == required {
		if _, err = tx.Exec(ctx, `UPDATE planets SET controlling_faction_id=$2 WHERE id=$1`, planetID, attacker); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE planet_invasions SET progress=$2,captured_at=$3 WHERE id=$1`, invasionID, progress, b.EndedAt)
	} else {
		_, err = tx.Exec(ctx, `UPDATE planet_invasions SET progress=$2 WHERE id=$1`, invasionID, progress)
	}
	return err
}
