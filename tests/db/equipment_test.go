package db_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gotest/internal/character"
	"gotest/internal/db"
	"gotest/internal/equipment"
)

const equipmentMigration = "20261114000100_equipment"

func equipmentFixture(t *testing.T) (*testStorage, context.Context, character.Actor, int64, int64) {
	t.Helper()
	s, ctx, actor, _ := merchantFixture(t, 0)
	mustExec(t, ctx, s, `UPDATE characters SET level=10,hp_current=50,hp_updated_at='2099-01-01',mp_current=40,mp_updated_at='2099-01-01',mp_regen_remainder=123,resources_revision=resources_revision+1 WHERE id=1`)
	var first, second int64
	for i, code := range []string{"sith_warrior_vendor_chest", "sith_warrior_starter_chest"} {
		var id int64
		if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 1,id FROM item_templates WHERE code=$1 RETURNING id`, code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = id
		} else {
			second = id
		}
	}
	return s, ctx, actor, first, second
}

func TestEquipmentEquipSwapRemovePreservesResourcesAndBaseStats(t *testing.T) {
	s, ctx, actor, first, second := equipmentFixture(t)
	service := equipment.NewService(db.NewEquipmentRepository(s.pool))
	before, err := service.View(ctx, actor, 1)
	if err != nil || len(before.Slots) != 14 || before.Revision != 0 || before.Attributes.HP != 100 {
		t.Fatalf("empty: %+v %v", before, err)
	}
	command := equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &first, ExpectedRevision: 0}
	worn, err := service.Change(ctx, actor, command)
	if err != nil || worn.Revision != 1 || worn.Attributes.HP != 240 || worn.Attributes.Total.Mastery != 18 || worn.Attributes.DamageBonus != 7 {
		t.Fatalf("equip: %+v %v", worn, err)
	}
	var hp, current, baseMastery, mp int
	var carry int64
	if err = s.pool.QueryRow(ctx, `SELECT hp,hp_current,mastery,mp_current,mp_regen_remainder FROM characters WHERE id=1`).Scan(&hp, &current, &baseMastery, &mp, &carry); err != nil {
		t.Fatal(err)
	}
	if hp != 240 || current != 120 || baseMastery != 10 || mp != 40 || carry != 123 {
		t.Fatalf("resources/base drift: %d %d %d %d %d", hp, current, baseMastery, mp, carry)
	}
	snapshot := characterStatsSnapshot(t, ctx, s)
	replay, err := service.Change(ctx, actor, command)
	if err != nil || replay.Revision != 1 || snapshot != characterStatsSnapshot(t, ctx, s) {
		t.Fatalf("duplicate changed state: %+v %v", replay, err)
	}
	bag, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	var equipped int
	for _, i := range bag.Items {
		if i.EquippedSlot != nil {
			equipped++
			if i.ID != first || *i.EquippedSlot != "chest" {
				t.Fatal("wrong bag flag")
			}
		}
	}
	if equipped != 1 {
		t.Fatal("missing bag flag")
	}
	swapped, err := service.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &second, ExpectedRevision: 1})
	if err != nil || swapped.Revision != 2 || swapped.Attributes.HP != 268 {
		t.Fatalf("swap: %+v %v", swapped, err)
	}
	if _, err = service.Change(ctx, actor, command); !errors.Is(err, equipment.ErrChanged) {
		t.Fatalf("late old command: %v", err)
	}
	removed, err := service.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ExpectedRevision: 2})
	if err != nil || removed.Revision != 3 || removed.Attributes.HP != 100 || removed.Attributes.Total != before.Attributes.Total {
		t.Fatalf("remove: %+v %v", removed, err)
	}
	if err = s.pool.QueryRow(ctx, `SELECT hp_current FROM characters WHERE id=1`).Scan(&current); err != nil || current != 50 {
		t.Fatalf("swap healed: %d %v", current, err)
	}
}

func TestEquipmentRejectsForeignClassSlotLevelAndOverflow(t *testing.T) {
	s, ctx, actor, id, _ := equipmentFixture(t)
	r := equipment.NewService(db.NewEquipmentRepository(s.pool))
	command := equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &id}
	wrong := command
	wrong.Slot = "head"
	if _, err := r.Change(ctx, actor, wrong); !errors.Is(err, equipment.ErrIncompatible) {
		t.Fatalf("slot: %v", err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=9 WHERE id=1`)
	if _, err := r.Change(ctx, actor, command); !errors.Is(err, equipment.ErrLevelRequired) {
		t.Fatalf("level: %v", err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1`)
	var foreign, wrongClass int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 3,id FROM item_templates WHERE code='trooper_vendor_chest' RETURNING id`).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	wrong.ItemID = &foreign
	wrong.Slot = "chest"
	if _, err := r.Change(ctx, actor, wrong); !errors.Is(err, equipment.ErrItemNotFound) {
		t.Fatalf("foreign: %v", err)
	}
	if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 1,id FROM item_templates WHERE code='trooper_vendor_chest' RETURNING id`).Scan(&wrongClass); err != nil {
		t.Fatal(err)
	}
	wrong.ItemID = &wrongClass
	if _, err := r.Change(ctx, actor, wrong); !errors.Is(err, equipment.ErrIncompatible) {
		t.Fatalf("class: %v", err)
	}
	mustExec(t, ctx, s, `UPDATE item_templates SET endurance=2147483647 WHERE code='sith_warrior_vendor_chest'`)
	if _, err := r.Change(ctx, actor, command); !errors.Is(err, equipment.ErrOverflow) {
		t.Fatalf("overflow: %v", err)
	}
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM character_equipment`).Scan(&count); err != nil || count != 0 {
		t.Fatal("invalid command changed slots", count, err)
	}
}

func TestEquipmentRollbackAndConcurrentChanges(t *testing.T) {
	s, ctx, actor, first, second := equipmentFixture(t)
	r := db.NewEquipmentRepository(s.pool)
	mustExec(t, ctx, s, `CREATE FUNCTION fail_equipment_update() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected equipment failure'; END $$;
 CREATE TRIGGER fail_equipment_update BEFORE UPDATE ON characters FOR EACH ROW WHEN(NEW.equipment_revision>OLD.equipment_revision) EXECUTE FUNCTION fail_equipment_update()`)
	before := characterStatsSnapshot(t, ctx, s)
	if _, err := r.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &first}); err == nil {
		t.Fatal("missing injected failure")
	}
	if before != characterStatsSnapshot(t, ctx, s) {
		t.Fatal("failed equip changed resources")
	}
	mustExec(t, ctx, s, `DROP TRIGGER fail_equipment_update ON characters`)
	start, done := make(chan struct{}), make(chan error, 2)
	for _, id := range []int64{first, second} {
		go func() {
			<-start
			_, err := r.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &id})
			done <- err
		}()
	}
	close(start)
	ok, conflicts := 0, 0
	for range 2 {
		err := <-done
		if err == nil {
			ok++
		} else if errors.Is(err, equipment.ErrChanged) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Fatalf("concurrency success/conflicts=%d/%d", ok, conflicts)
	}
	view, err := r.View(ctx, actor, 1)
	if err != nil || view.Revision != 1 {
		t.Fatalf("revision: %+v %v", view, err)
	}
}

func TestEquipmentRechecksExpiredSessionAfterTemplateWait(t *testing.T) {
	s, ctx, actor, id, _ := equipmentFixture(t)
	blocker, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(ctx)
	var pid int
	if err = blocker.QueryRow(ctx, `SELECT pg_backend_pid() FROM item_templates WHERE code='sith_warrior_vendor_chest' FOR UPDATE`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := db.NewEquipmentRepository(s.pool).Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &id})
		done <- err
	}()
	awaitResetUserLock(t, ctx, s, pid, done)
	mustExec(t, ctx, s, `UPDATE sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE user_id=1`)
	if err = blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("stale session: %v", err)
	}
	var revision int64
	if err = s.pool.QueryRow(ctx, `SELECT equipment_revision FROM characters WHERE id=1`).Scan(&revision); err != nil || revision != 0 {
		t.Fatal(revision, err)
	}
}

func TestEquipmentPairedSlotsCannotShareAnInstance(t *testing.T) {
	s, ctx, actor, first, second := equipmentFixture(t)
	r := db.NewEquipmentRepository(s.pool)
	mustExec(t, ctx, s, `UPDATE item_templates SET slot='implant' WHERE code IN ('sith_warrior_vendor_chest','sith_warrior_starter_chest')`)
	for i, id := range []int64{first, second} {
		if _, err := r.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: fmt.Sprintf("implant_%d", i+1), ItemID: &id, ExpectedRevision: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "implant_2", ItemID: &first, ExpectedRevision: 2}); !errors.Is(err, equipment.ErrIncompatible) {
		t.Fatalf("same instance in two slots: %v", err)
	}
}
