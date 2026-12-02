package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"gotest/internal/world"
)

// Select before evaluating its outcome: an expired newer order must never
// reactivate an older one. A single query loads the order and its total progress
// for all planets; write paths refresh it after acquiring contested locks.
func worldMajorOrder(ctx context.Context, tx pgx.Tx, faction int) (*world.MajorOrder, error) {
	return worldMajorOrderAt(ctx, tx, faction, nil)
}

func worldMajorOrderAt(ctx context.Context, tx pgx.Tx, faction int, at *time.Time) (*world.MajorOrder, error) {
	order := &world.MajorOrder{}
	err := tx.QueryRow(ctx, `WITH at AS MATERIALIZED (SELECT COALESCE($2::timestamptz,clock_timestamp()) AS now),
 latest AS (SELECT o.* FROM major_orders o,at WHERE o.faction_id=$1 AND o.starts_at<=at.now
 ORDER BY o.starts_at DESC,o.id DESC LIMIT 1)
 SELECT o.code,o.title,o.planet_id,p.name,o.location_id,l.name,o.required_victories,
 (SELECT count(*) FROM major_order_victories WHERE major_order_id=o.id),o.starts_at,o.ends_at,
 CASE WHEN o.completed_at IS NOT NULL THEN 'completed' WHEN at.now>=o.ends_at THEN 'expired' ELSE 'active' END
 FROM latest o JOIN planets p ON p.id=o.planet_id JOIN locations l ON l.id=o.location_id CROSS JOIN at`, faction, at).
		Scan(&order.Code, &order.Title, &order.PlanetID, &order.PlanetName, &order.LocationID, &order.LocationName,
			&order.RequiredVictories, &order.Victories, &order.StartsAt, &order.EndsAt, &order.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return order, err
}

// Owned and core worlds do not depend on orders. Besides avoiding unnecessary
// reads, this preserves the ordinary policy for pre-order historical encounters.
func worldAccessAt(ctx context.Context, tx pgx.Tx, faction int, planet world.Planet, at *time.Time) (world.Destination, error) {
	ordinary := world.Access(faction, planet, true)
	if ordinary.CanTravel || planet.CoreFaction != nil {
		return ordinary, nil
	}
	if planet.ControllingFaction != nil {
		invasion, err := worldInvasionAt(ctx, tx, faction, at)
		if err != nil {
			return world.Destination{}, err
		}
		return world.AccessWithOperations(faction, planet, true, nil, invasion), nil
	}
	order, err := worldMajorOrderAt(ctx, tx, faction, at)
	if err != nil {
		return world.Destination{}, err
	}
	return world.AccessWithMajorOrder(faction, planet, true, order), nil
}
