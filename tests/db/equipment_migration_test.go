package db_test

import (
	"errors"
	"strings"
	"testing"

	"gotest/internal/character"
	"gotest/internal/db"
	"gotest/internal/equipment"
)

func TestEquipmentMigrationPreservesExistingStateAndGuardsRollback(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, equipmentMigration)
	const snapshot = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM users t),
 (SELECT jsonb_agg(to_jsonb(t)-'force_tech_power'-'armor_rating'-'equipment_hp_bonus'-'equipment_revision' ORDER BY id) FROM characters t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallets t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM character_items t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, equipmentMigration+"."+direction+".sql")
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || after != before {
			t.Fatalf("%s changed existing state: %v", direction, err)
		}
	}
	// A downgrade must not silently discard bonuses that were applied to HP.
	mustExec(t, ctx, s, `UPDATE characters SET equipment_hp_bonus=14,hp=hp+14 WHERE id=1`)
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, migrationSQL(t, equipmentMigration+".down.sql"))
	if err == nil || !strings.Contains(err.Error(), "unequip all items") {
		t.Fatalf("unsafe rollback accepted: %v", err)
	}
	if _, err = conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var bonus, slots int
	if err = conn.QueryRow(ctx, `SELECT equipment_hp_bonus,(SELECT count(*) FROM equipment_slots) FROM characters WHERE id=1`).Scan(&bonus, &slots); err != nil || bonus != 14 || slots != 14 {
		t.Fatalf("failed rollback lost state: %d %d %v", bonus, slots, err)
	}
}

func TestEquipmentGuardsSelectedCharacterAndRevokedSession(t *testing.T) {
	s, ctx, actor, id, _ := equipmentFixture(t)
	r := db.NewEquipmentRepository(s.pool)
	in := equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &id}
	for _, state := range []struct {
		sql  string
		want error
	}{
		{`UPDATE users SET character_id=2 WHERE id=1`, character.ErrSelectionChanged},
		{`UPDATE users SET character_id=NULL WHERE id=1`, character.ErrSelectionRequired},
		{`UPDATE users SET character_id=1 WHERE id=1; DELETE FROM sessions WHERE user_id=1`, character.ErrUnauthenticated},
	} {
		mustExec(t, ctx, s, state.sql)
		if _, err := r.View(ctx, actor, 1); !errors.Is(err, state.want) {
			t.Fatalf("read guard: %v", err)
		}
		if _, err := r.Change(ctx, actor, in); !errors.Is(err, state.want) {
			t.Fatalf("write guard: %v", err)
		}
	}
	var count, hp int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_equipment),hp FROM characters WHERE id=1`).Scan(&count, &hp); err != nil || count != 0 || hp != 100 {
		t.Fatalf("unauthorized change: %d %d %v", count, hp, err)
	}
}
