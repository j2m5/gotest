package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"gotest/internal/world"
)

// Select the latest started operation before evaluating its outcome so an
// archived invasion never reopens an older operation for either participant.
func worldInvasionAt(ctx context.Context, tx pgx.Tx, faction int, at *time.Time) (*world.Invasion, error) {
	invasion := &world.Invasion{}
	err := tx.QueryRow(ctx, `WITH at AS MATERIALIZED (SELECT COALESCE($2::timestamptz,clock_timestamp()) AS now),
 latest AS (SELECT i.* FROM planet_invasions i,at
 WHERE (i.attacker_faction_id=$1 OR i.defender_faction_id=$1) AND i.starts_at<=at.now
 ORDER BY i.starts_at DESC,i.id DESC LIMIT 1)
 SELECT i.code,i.title,i.planet_id,p.name,i.location_id,l.name,
 a.id,a.code,a.name,d.id,d.code,d.name,
 CASE WHEN i.attacker_faction_id=$1 THEN 'attacker' ELSE 'defender' END,t.name,
 i.required_progress,i.starts_at,i.ends_at,
 CASE WHEN i.captured_at IS NOT NULL THEN 'captured' WHEN at.now>=i.ends_at THEN 'repelled' ELSE 'active' END
 FROM latest i JOIN planets p ON p.id=i.planet_id JOIN locations l ON l.id=i.location_id
 JOIN factions a ON a.id=i.attacker_faction_id JOIN factions d ON d.id=i.defender_faction_id
 JOIN location_npcs n ON n.id=CASE WHEN i.attacker_faction_id=$1 THEN i.attacker_target_id ELSE i.defender_target_id END
 JOIN npc_templates t ON t.id=n.npc_template_id CROSS JOIN at`, faction, at).
		Scan(&invasion.Code, &invasion.Title, &invasion.PlanetID, &invasion.PlanetName, &invasion.LocationID, &invasion.LocationName,
			&invasion.Attacker.ID, &invasion.Attacker.Code, &invasion.Attacker.Name,
			&invasion.Defender.ID, &invasion.Defender.Code, &invasion.Defender.Name,
			&invasion.Role, &invasion.TargetName, &invasion.RequiredProgress,
			&invasion.StartsAt, &invasion.EndsAt, &invasion.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return invasion, err
}

// Navigation runs in a repeatable-read transaction, so the displayed score and
// the planet's ownership describe the same instant. Travel and combat only need
// the operation's terms and can skip the outpost tally.
func worldInvasionOverview(ctx context.Context, tx pgx.Tx, faction int) (*world.Invasion, error) {
	invasion, err := worldInvasionAt(ctx, tx, faction, nil)
	if err != nil || invasion == nil {
		return invasion, err
	}
	err = tx.QueryRow(ctx, `SELECT progress,combat_progress,outpost_progress,outposts_held,outposts_total
 FROM invasion_scores WHERE invasion_id=(SELECT id FROM planet_invasions WHERE code=$1)`, invasion.Code).
		Scan(&invasion.Progress, &invasion.CombatProgress, &invasion.OutpostProgress, &invasion.OutpostsHeld, &invasion.OutpostsTotal)
	return invasion, err
}

// Dedicated placements stay hidden outside their side's active operation,
// including for the ordinary owner of the world. Ordinary placements never
// invoke this query, preserving historical core encounters before this schema.
func worldInvasionTargetAt(ctx context.Context, tx pgx.Tx, faction int, at *time.Time) (int, error) {
	var target int
	err := tx.QueryRow(ctx, `WITH at AS MATERIALIZED (SELECT COALESCE($2::timestamptz,clock_timestamp()) AS now),
 latest AS (SELECT i.* FROM planet_invasions i,at
 WHERE (i.attacker_faction_id=$1 OR i.defender_faction_id=$1) AND i.starts_at<=at.now
 ORDER BY i.starts_at DESC,i.id DESC LIMIT 1)
 SELECT CASE WHEN i.attacker_faction_id=$1 THEN i.attacker_target_id ELSE i.defender_target_id END
 FROM latest i JOIN planets p ON p.id=i.planet_id CROSS JOIN at
 WHERE i.captured_at IS NULL AND at.now<i.ends_at AND p.core_faction_id IS NULL
 AND p.controlling_faction_id=i.defender_faction_id`, faction, at).Scan(&target)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return target, err
}
