package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
)

func (r *CharacterRepository) Profile(ctx context.Context, actor character.Actor, id int) (*character.PublicProfile, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err := authenticateCharacterActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	profile := &character.PublicProfile{}
	err = tx.QueryRow(ctx, `SELECT c.id,c.name,c.faction_id,c.class_id,c.level,c.avatar,role.name
		FROM characters c JOIN users u ON u.id=c.user_id
		JOIN account_roles role ON role.id=u.role_id WHERE c.id=$1`, id).Scan(
		&profile.ID, &profile.Name, &profile.FactionID, &profile.ClassID, &profile.Level, &profile.Avatar, &profile.AccountRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, character.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return profile, nil
}

func (r *CharacterRepository) AccountAchievements(ctx context.Context, actor character.Actor) (*character.AccountAchievements, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err := authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	result := &character.AccountAchievements{Achievements: []character.AccountAchievement{}}
	rows, err := tx.Query(ctx, `SELECT p.code,p.name,ua.created_at
		FROM user_achievements ua JOIN battle_achievement_plans p
		ON p.battle_id=ua.battle_id AND p.achievement_id=ua.achievement_id
		WHERE ua.user_id=$1 ORDER BY ua.created_at DESC,ua.achievement_id ASC`, actor.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry character.AccountAchievement
		if err := rows.Scan(&entry.Code, &entry.Name, &entry.EarnedAt); err != nil {
			return nil, err
		}
		result.Achievements = append(result.Achievements, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
