package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/ability"
	"gotest/internal/character"
)

// An active encounter owns its speed bonus, including the zero default in
// historical snapshots. Outside combat the bar previews the current equipment.
func characterAbilityAlacrity(ctx context.Context, tx pgx.Tx, characterID int) (float64, error) {
	var data []byte
	err := tx.QueryRow(ctx, `SELECT e.rules FROM battles b LEFT JOIN battle_executions e ON e.battle_id=b.id
 WHERE b.character_id=$1 AND b.status='active'`, characterID).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		stats, err := characterAttributes(ctx, tx, characterID)
		return stats.Secondary.AlacrityPercent, err
	}
	if err != nil || data == nil {
		return 0, err
	}
	rules, err := decodeBattleRules(data)
	return rules.PlayerAlacrityPercent, err
}

type AbilityRepository struct{ pool *pgxpool.Pool }

func NewAbilityRepository(pool *pgxpool.Pool) *AbilityRepository {
	return &AbilityRepository{pool: pool}
}

const learnedAbilitiesQuery = `SELECT a.id,a.code,a.name,COALESCE(a.description,''),a.icon,
 COALESCE(upgrade.damage,a.damage),a.heal,COALESCE(upgrade.mp_cost,a.mp_cost),a.cooldown_ms,
 COALESCE(p.attack_type,'melee'),COALESCE(upgrade.rank,1),ca.ready_at FROM character_abilities ca
 JOIN characters c ON c.id=ca.character_id
 JOIN class_abilities allowed ON allowed.class_id=c.class_id AND allowed.ability_id=ca.ability_id
 JOIN abilities a ON a.id=ca.ability_id LEFT JOIN ability_attack_types p ON p.ability_id=a.id
 LEFT JOIN LATERAL (
     SELECT r.rank,r.damage,r.mp_cost FROM ability_ranks r
     WHERE r.ability_id=a.id AND r.required_level<=c.level
     ORDER BY r.rank DESC LIMIT 1
 ) upgrade ON true
 WHERE ca.character_id=$1 `

func scanOwnedAbility(row pgx.Row) (ability.Owned, error) {
	var owned ability.Owned
	err := row.Scan(&owned.ID, &owned.Code, &owned.Name, &owned.Description, &owned.Icon,
		&owned.Damage, &owned.Heal, &owned.MPCost, &owned.CooldownMS, &owned.AttackType, &owned.Rank, &owned.ReadyAt)
	return owned, err
}

func (r *AbilityRepository) List(ctx context.Context, actor character.Actor, characterID int) (*ability.Loadout, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	if err = requireSelectedCharacter(ctx, tx, actor, characterID); err != nil {
		return nil, err
	}
	c, err := scanCharacter(tx.QueryRow(ctx, `SELECT `+characterColumns+` FROM characters WHERE id=$1 AND user_id=$2`, characterID, actor.UserID))
	if err != nil {
		return nil, err
	}
	alacrity, err := characterAbilityAlacrity(ctx, tx, characterID)
	if err != nil {
		return nil, err
	}
	result := &ability.Loadout{Character: c, ObservedAt: c.Regeneration.ObservedAt, GlobalCooldownMS: ability.GlobalCooldownMS(alacrity), Abilities: []ability.Owned{}}
	if err = tx.QueryRow(ctx, `SELECT global_cooldown_ready_at FROM characters WHERE id=$1`, characterID).Scan(&result.GlobalReadyAt); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, learnedAbilitiesQuery+` ORDER BY a.id`, characterID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		owned, err := scanOwnedAbility(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		owned.Availability = ability.AvailabilityAt(owned.Definition, owned.ReadyAt, result.GlobalReadyAt, c.HPCurrent, c.MPCurrent, result.ObservedAt)
		owned.EffectiveCooldownMS = ability.EffectiveCooldownMS(owned.CooldownMS, alacrity)
		result.Abilities = append(result.Abilities, owned)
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
