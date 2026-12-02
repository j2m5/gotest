package db

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
	"gotest/internal/outpost"
)

// Old schemas and ordinary encounters never consult outpost tables.
func isOutpostSpawn(ctx context.Context, tx pgx.Tx, spawnID int) (bool, error) {
	var code string
	err := tx.QueryRow(ctx, `SELECT n.code FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE s.id=$1`, spawnID).Scan(&code)
	return strings.HasPrefix(code, "outpost_"), err
}

// The caller owns its character. Both direct strikes and guard combat then lock
// planet, outpost, spawn, battle; surrender never acquires another character.
func lockOutpostForSpawn(ctx context.Context, tx pgx.Tx, spawnID int, placementCode string) (int, error) {
	if !strings.HasPrefix(placementCode, "outpost_") {
		return 0, nil
	}
	var outpostID, planetID int
	err := tx.QueryRow(ctx, `SELECT o.id,l.planet_id FROM npc_spawns s JOIN outpost_garrisons g ON g.location_npc_id=s.location_npc_id JOIN outposts o ON o.id=g.outpost_id JOIN locations l ON l.id=o.location_id WHERE s.id=$1`, spawnID).Scan(&outpostID, &planetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, combat.ErrNPCUnavailable
	}
	if err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `SELECT id FROM planets WHERE id=$1 FOR NO KEY UPDATE`, planetID); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `SELECT id FROM outposts WHERE id=$1 FOR UPDATE`, outpostID); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT r.id FROM outpost_rounds r JOIN outpost_guard_battles g ON g.round_id=r.id JOIN battles b ON b.id=g.battle_id JOIN outpost_fronts f ON f.outpost_id=r.outpost_id WHERE r.outpost_id=$1 AND b.status='active' AND (r.captured_at IS NOT NULL OR f.operation_key IS DISTINCT FROM r.operation_key OR f.round_number<>r.round_number) ORDER BY r.id`, outpostID)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if err = surrenderOutpostGuards(ctx, tx, id); err != nil {
			return 0, err
		}
	}
	return outpostID, nil
}

func outpostSpawnAvailable(ctx context.Context, tx pgx.Tx, spawnID, faction int, stamp string) (bool, error) {
	var available bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM npc_spawns s JOIN outpost_garrisons g ON g.location_npc_id=s.location_npc_id JOIN outpost_fronts f ON f.outpost_id=g.outpost_id
 WHERE s.id=$1 AND f.assault_key=$3 AND f.operation_key IS NOT NULL AND f.hp>0
 AND g.faction_id IS NOT DISTINCT FROM f.owner_faction_id AND f.owner_faction_id IS DISTINCT FROM $2::integer
 AND ($2=f.attacker_faction_id OR $2=f.defender_faction_id)
 AND NOT EXISTS(SELECT 1 FROM outpost_guard_battles gb JOIN battles b ON b.id=gb.battle_id WHERE gb.round_id=f.round_id AND gb.slot=s.slot AND b.status IN ('active','won')))`, spawnID, faction, stamp).Scan(&available)
	return available, err
}

func bindOutpostGuard(ctx context.Context, tx pgx.Tx, outpostID int, b *combat.Battle, stamp string) error {
	round, err := ensureOutpostRound(ctx, tx, outpostID, stamp)
	if errors.Is(err, outpost.ErrUnavailable) {
		return combat.ErrNPCUnavailable
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outpost_guard_battles(battle_id,round_id,slot,damage) SELECT $1,$2,slot,0 FROM npc_spawns WHERE id=$3`, b.ID, round, b.NPC.SpawnID)
	if err == nil {
		b.OutpostRoundID = round
	}
	return err
}

// The planet/outpost locks already belong to this command. A queued ability
// may have crossed a wall-clock operation deadline since acquiring them.
func refreshOutpostExecution(ctx context.Context, tx pgx.Tx, f combat.Frame) (combat.Frame, error) {
	if f.Battle.OutpostRoundID == 0 || f.Battle.Status != combat.Active {
		return f, nil
	}
	var current bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM outpost_rounds r JOIN outpost_fronts f ON f.outpost_id=r.outpost_id WHERE r.id=$1 AND f.round_id=r.id AND r.captured_at IS NULL)`, f.Battle.OutpostRoundID).Scan(&current)
	if err != nil || current {
		return f, err
	}
	if err = surrenderOutpostGuards(ctx, tx, f.Battle.OutpostRoundID); err != nil {
		return f, err
	}
	b, err := scanBattle(tx.QueryRow(ctx, `SELECT `+battleColumns+` FROM battles WHERE id=$1`, f.Battle.ID))
	if err != nil {
		return f, err
	}
	b.OutpostRoundID = f.Battle.OutpostRoundID
	return loadExecution(ctx, tx, b)
}

// Victories have already paid normal PvE rewards in their atomic combat action.
// Surviving encounters capitulate on capture, or withdraw when their operation
// ends. No rewards or character locks belong here: the actor can be different.
func surrenderOutpostGuards(ctx context.Context, tx pgx.Tx, roundID int64) error {
	var captured bool
	if err := tx.QueryRow(ctx, `SELECT captured_at IS NOT NULL FROM outpost_rounds WHERE id=$1`, roundID).Scan(&captured); err != nil {
		return err
	}
	status := combat.OperationEnded
	if captured {
		status = combat.Surrendered
	}
	rows, err := tx.Query(ctx, `SELECT s.id FROM npc_spawns s WHERE EXISTS(SELECT 1 FROM outpost_guard_battles g JOIN battles b ON b.id=g.battle_id WHERE g.round_id=$1 AND b.status='active' AND b.npc_spawn_id=s.id) ORDER BY s.id FOR UPDATE`, roundID)
	if err != nil {
		return err
	}
	_, err = pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return err
	}
	rows, err = tx.Query(ctx, `SELECT b.id FROM battles b JOIN outpost_guard_battles g ON g.battle_id=b.id WHERE g.round_id=$1 AND b.status='active' ORDER BY b.id FOR UPDATE OF b`, roundID)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range ids {
		b, err := scanBattle(tx.QueryRow(ctx, `UPDATE battles SET status=$2,npc_hp_current=npc_hp,ended_at=GREATEST(clock_timestamp(),created_at) WHERE id=$1 RETURNING `+battleColumns, id, status))
		if err != nil {
			return err
		}
		var sequence int
		err = tx.QueryRow(ctx, `UPDATE battle_executions SET next_action_at=NULL,retry_count=0,retry_at=NULL,event_sequence=event_sequence+1 WHERE battle_id=$1 RETURNING event_sequence`, id).Scan(&sequence)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			event := combat.Event{Kind: string(status), Actor: "system", Sequence: sequence, NPCHP: b.NPC.HPCurrent, OccurredAt: *b.EndedAt}
			if err = tx.QueryRow(ctx, `SELECT hp_current,mp_current FROM characters WHERE id=$1`, b.CharacterID).Scan(&event.CharacterHP, &event.CharacterMP); err != nil {
				return err
			}
			if err = appendCombatEvents(ctx, tx, id, []combat.Event{event}); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(ctx, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, b.NPC.SpawnID); err != nil {
			return err
		}
	}
	return nil
}

func recordOutpostGuardDamage(ctx context.Context, tx pgx.Tx, b *combat.Battle, events []combat.Event) error {
	if b.OutpostRoundID == 0 {
		return nil
	}
	var damage int64
	for _, event := range events {
		if event.Actor == "player" && event.Damage > 0 {
			damage += int64(event.Damage)
		}
	}
	if damage == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE outpost_guard_battles SET damage=damage+$2 WHERE battle_id=$1`, b.ID, damage)
	return err
}
