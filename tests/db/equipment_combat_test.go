package db_test

import (
	"errors"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"testing"
)

func TestEquipmentAffectsRealCombatAndCannotChangeDuringBattle(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	mustExec(t, ctx, s, `UPDATE location_npcs SET level=1,rank='normal' WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, in.NPCSpawnID)
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=2;
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2`)
	var itemID int64
	var abilityID int
	if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 2,id FROM item_templates WHERE code='jedi_consular_vendor_chest' RETURNING id`).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT ability_id FROM character_abilities WHERE character_id=2 LIMIT 1`).Scan(&abilityID); err != nil {
		t.Fatal(err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	command := equipment.Change{CharacterID: 2, Slot: "chest", ItemID: &itemID}
	if _, err := gear.Change(ctx, actor, command); err != nil {
		t.Fatal(err)
	}
	battles := seededCombatRepository(s.pool, ordinaryCombatSeed)
	start, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	if start.Character.HP != 240 {
		t.Fatalf("combat HP ignored equipment: %+v", start.Character)
	}
	if _, err = gear.Change(ctx, actor, equipment.Change{CharacterID: 2, Slot: "chest", ExpectedRevision: 1}); !errors.Is(err, combat.ErrInBattle) {
		t.Fatalf("unequipped in combat: %v", err)
	}
	if replay, err := gear.Change(ctx, actor, command); err != nil || replay.Revision != 1 {
		t.Fatalf("same state retry: %+v %v", replay, err)
	}
	used, err := battles.Use(ctx, actor, start.Battle.ID, combat.UseInput{CharacterID: 2, AbilityID: abilityID, Key: "gear-hit"})
	if err != nil {
		t.Fatal(err)
	}
	view, err := battles.View(ctx, actor, used.Battle.ID, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	var damage int
	for _, event := range view.Events {
		if event.Kind == "player_ability" {
			damage = event.Damage
		}
	}
	if damage != 22 {
		t.Fatalf("gear attack %d, want15+ceil(18*.20+12*.23)=22", damage)
	}
	mustExec(t, ctx, s, `UPDATE battle_executions SET next_action_at=clock_timestamp() WHERE battle_id=$1`, start.Battle.ID)
	if worked, err := battles.ProcessDue(ctx); err != nil || !worked {
		t.Fatal(worked, err)
	}
	view, err = battles.View(ctx, actor, used.Battle.ID, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	damage = 0
	for _, event := range view.Events {
		if event.Kind == "npc_ability" {
			damage = event.Damage
		}
	}
	if damage != 4 {
		t.Fatalf("NPC ignores gear armor: %d", damage)
	}
	if _, err = battles.Retreat(ctx, actor, start.Battle.ID, 2); err != nil {
		t.Fatal(err)
	}
	if _, err = gear.Change(ctx, actor, equipment.Change{CharacterID: 2, Slot: "chest", ExpectedRevision: 1}); err != nil {
		t.Fatal(err)
	}
}
