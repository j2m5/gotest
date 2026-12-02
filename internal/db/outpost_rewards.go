package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"gotest/internal/outpost"
	"gotest/internal/progression"
	"gotest/internal/wallet"
)

// The caller holds the planet and fortification locks and has recorded the
// final hit. Reserve the reward for everyone here; credit other characters in
// their own transactions so one contested fortification cannot lock two actors.
func finishOutpostCapture(ctx context.Context, tx pgx.Tx, roundID int64, factionID int) error {
	var outpostID, roundNumber, maxHP, experience, credits int
	var operation string
	err := tx.QueryRow(ctx, `UPDATE outpost_rounds r SET hp=0,captured_at=clock_timestamp(),captured_by_faction_id=$2
 FROM outpost_fronts f WHERE r.id=$1 AND f.round_id=r.id AND r.captured_at IS NULL
 AND r.owner_faction_id IS DISTINCT FROM $2 AND $2 IN (f.attacker_faction_id,f.defender_faction_id)
 RETURNING r.outpost_id,r.operation_key,r.round_number,f.max_hp,f.capture_experience,f.capture_credits`,
		roundID, factionID).Scan(&outpostID, &operation, &roundNumber, &maxHP, &experience, &credits)
	if errors.Is(err, pgx.ErrNoRows) {
		return outpost.ErrUnavailable
	}
	if err != nil {
		return err
	}
	if err := surrenderOutpostGuards(ctx, tx, roundID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outpost_rewards(round_id,character_id,damage,experience,credits)
 SELECT $1,hits.character_id,sum(hits.damage),$2,$3 FROM (
     SELECT character_id,damage FROM outpost_strikes WHERE round_id=$1
     UNION ALL SELECT b.character_id,g.damage FROM outpost_guard_battles g JOIN battles b ON b.id=g.battle_id
       WHERE g.round_id=$1 AND b.faction_id=$4
 ) hits WHERE hits.damage>0 GROUP BY hits.character_id`, roundID, experience, credits, factionID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outpost_rounds(outpost_id,operation_key,round_number,owner_faction_id,hp)
 VALUES($1,$2,$3,$4,$5)`, outpostID, operation, roundNumber+1, factionID, maxHP)
	if err != nil {
		return err
	}
	var weighted bool
	if err = tx.QueryRow(ctx, `SELECT to_regprocedure('settle_invasion_score(integer,timestamp with time zone)') IS NOT NULL`).Scan(&weighted); err != nil {
		return err
	}
	if weighted {
		// The planet lock serializes this with battle credit. Existing fronts
		// transfer every installation when settlement changes planetary ownership.
		_, err = tx.Exec(ctx, `SELECT settle_invasion_score(i.id,r.captured_at)
 FROM planet_invasions i JOIN outpost_rounds r ON r.operation_key='invasion:'||i.id WHERE r.id=$1`, roundID)
	}
	return err
}

// deliverOutpostReward runs with the recipient character locked first. XP,
// credits and the delivery marker all roll back together on failure.
func (r *OutpostRepository) deliverOutpostReward(ctx context.Context, tx pgx.Tx, roundID int64, characterID int) error {
	var experience, credits int64
	var name string
	err := tx.QueryRow(ctx, `SELECT w.experience,w.credits,o.name FROM outpost_rewards w
 JOIN outpost_rounds r ON r.id=w.round_id JOIN outposts o ON o.id=r.outpost_id
 WHERE w.round_id=$1 AND w.character_id=$2 AND w.delivered_at IS NULL FOR UPDATE OF w`, roundID, characterID).Scan(&experience, &credits, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	key := fmt.Sprintf("outpost:%d:%d", roundID, characterID)
	if _, err = NewProgressionRepository(r.pool).GrantInTx(ctx, tx, progression.Reward{CharacterID: characterID, Key: key, Experience: experience}); err != nil {
		return err
	}
	if _, err = NewWalletRepository(r.pool).ApplyInTx(ctx, tx, wallet.Operation{
		CharacterID: characterID, Key: key, Currency: wallet.Credits, Amount: credits,
		Source: "outpost", Description: "Захват форпоста «" + name + "»",
	}); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE outpost_rewards SET delivered_at=clock_timestamp() WHERE round_id=$1 AND character_id=$2`, roundID, characterID)
	return err
}

// DeliverNextReward also handles offline players and rewards pending at restart.
func (r *OutpostRepository) DeliverNextReward(ctx context.Context) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer rollbackCharacterTx(tx)
	var roundID int64
	var characterID int
	err = tx.QueryRow(ctx, `SELECT w.round_id,w.character_id FROM outpost_rewards w
 JOIN characters c ON c.id=w.character_id WHERE w.delivered_at IS NULL AND w.retry_at<=statement_timestamp()
 ORDER BY w.retry_at,w.round_id,w.character_id LIMIT 1 FOR UPDATE OF c SKIP LOCKED`).Scan(&roundID, &characterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	award, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	if cause := r.deliverOutpostReward(ctx, award, roundID, characterID); cause != nil {
		if err = award.Rollback(ctx); err != nil {
			return false, errors.Join(cause, err)
		}
		if _, err = tx.Exec(ctx, `UPDATE outpost_rewards SET retry_at=clock_timestamp()+interval '30 seconds'
 WHERE round_id=$1 AND character_id=$2 AND delivered_at IS NULL`, roundID, characterID); err != nil {
			return false, errors.Join(cause, err)
		}
		return true, errors.Join(cause, tx.Commit(ctx))
	}
	if err = award.Commit(ctx); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
