package db_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestInvasionMigrationRoundTripWithoutHistory(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, "20261125000100_planet_invasions")
	for _, name := range []string{"20261125000100_planet_invasions.up.sql", "20261125000100_planet_invasions.down.sql", "20261125000100_planet_invasions.up.sql"} {
		if _, err := s.pool.Exec(ctx, migrationSQL(t, name)); err != nil {
			var pg *pgconn.PgError
			if errors.As(err, &pg) {
				t.Fatalf("%s: %#v", name, pg)
			}
			t.Fatal(err)
		}
	}
}

func TestInvasionMigrationRejectsInvalidTermsAndOverlap(t *testing.T) {
	f := newInvasionFixture(t, 2, time.Hour)
	// Each INSERT changes exactly the invalid term under test. Start in a later,
	// nonoverlapping window so the overlap guard cannot mask another invariant.
	fields := []string{"i.planet_id", "i.location_id", "i.attacker_faction_id", "i.defender_faction_id", "i.attacker_target_id", "i.defender_target_id", "2", "i.ends_at", "i.ends_at+interval '1 hour'"}
	for _, tc := range []struct {
		name  string
		index int
		value string
	}{
		{"same_faction", 2, "i.defender_faction_id"},
		{"same_target", 4, "i.defender_target_id"},
		{"ordinary_target", 4, "(SELECT id FROM location_npcs WHERE location_id=i.location_id AND code !~ '^invasion_' ORDER BY id LIMIT 1)"},
		{"wrong_location", 1, "(SELECT id FROM locations WHERE planet_id=i.planet_id AND id<>i.location_id LIMIT 1)"},
		{"infinite_end", 8, "'infinity'::timestamptz"},
		{"zero_goal", 6, "0"},
		{"overlap", 7, "i.starts_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := append([]string{}, fields...)
			values[tc.index] = tc.value
			query := `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at) SELECT 'invalid_` + tc.name + `','Invalid',` + strings.Join(values, ",") + ` FROM planet_invasions i WHERE id=$1`
			_, err := f.s.pool.Exec(f.ctx, query, f.id)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || (pg.Code != "23514" && pg.Code != "23503") {
				t.Fatalf("invalid invasion accepted: %v", err)
			}
		})
	}
}

func TestInvasionMigrationRejectsCoreAndNeutralTargets(t *testing.T) {
	for _, core := range []bool{false, true} {
		t.Run(strconv.FormatBool(core), func(t *testing.T) {
			f := newInvasionFixture(t, 2, time.Hour)
			if !core {
				mustExec(t, f.ctx, f.s, `UPDATE planets SET controlling_faction_id=NULL WHERE code='manaan'`)
			}
			_, err := f.s.pool.Exec(f.ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
  SELECT 'invalid_target','Invalid',CASE WHEN $2 THEN (SELECT id FROM planets WHERE core_faction_id=i.defender_faction_id LIMIT 1) ELSE planet_id END,
  CASE WHEN $2 THEN (SELECT l.id FROM locations l JOIN planets p ON p.id=l.planet_id WHERE p.core_faction_id=i.defender_faction_id ORDER BY l.id LIMIT 1) ELSE location_id END,
  attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,2,ends_at,ends_at+interval '1 hour' FROM planet_invasions i WHERE id=$1`, f.id, core)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != "23514" {
				t.Fatalf("invalid target accepted: %v", err)
			}
		})
	}
}

func TestInvasionMigrationCannotDowngradeHistory(t *testing.T) {
	f := newInvasionFixture(t, 2, time.Hour)
	// Roll back the rejected DDL's explicit transaction on its own connection.
	conn, err := f.s.pool.Acquire(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(f.ctx, migrationSQL(t, "20261125000100_planet_invasions.down.sql"))
	if err == nil {
		t.Fatal("downgrade erased issued invasion")
	}
	if _, err := conn.Exec(context.Background(), `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	f.outcome(t, 0, 0, false)
}
