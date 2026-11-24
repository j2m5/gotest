package db_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"gotest/internal/ability"
	"gotest/internal/auth"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
)

func TestAlacrityUsesEquipmentForBothTimersAndKeepsCastDeadlines(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	token := sessionFor(t, ctx, s, actor.UserID, "a", time.Now().Add(time.Hour))
	actor.SessionHash = auth.TokenDigest(token)
	mustExec(t, ctx, s, `UPDATE characters SET level=10,alacrity=60 WHERE id=2;
 UPDATE item_templates SET alacrity=100 WHERE code='jedi_consular_vendor_chest';
 INSERT INTO character_abilities(character_id,ability_id) SELECT 2,ability_id FROM class_abilities
 WHERE class_id=(SELECT class_id FROM characters WHERE id=2) ON CONFLICT DO NOTHING`)
	var itemID int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 2,id FROM item_templates WHERE code='jedi_consular_vendor_chest' RETURNING id`).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	worn, err := gear.Change(ctx, actor, equipment.Change{CharacterID: 2, Slot: "chest", ItemID: &itemID})
	if err != nil {
		t.Fatal(err)
	}
	abilities := db.NewAbilityRepository(s.pool)
	preview, err := abilities.List(ctx, actor, 2)
	if err != nil || len(preview.Abilities) != 2 {
		t.Fatal(preview, err)
	}
	skill := preview.Abilities[1]
	if preview.GlobalCooldownMS != 1486 || skill.CooldownMS != 6000 || skill.EffectiveCooldownMS != 5941 {
		t.Fatalf("preview with 160 rating: GCD %d ms, base %d ms, effective %d ms", preview.GlobalCooldownMS, skill.CooldownMS, skill.EffectiveCooldownMS)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	use, err := abilities.PrepareUseInTx(ctx, tx, 2, skill.ID)
	if err != nil || use.ReadyAt.Sub(use.UsedAt) != 5941*time.Millisecond || use.GlobalReadyAt.Sub(use.UsedAt) != 1486*time.Millisecond {
		t.Fatalf("ability preparation with equipped gear: %+v, %v", use, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	battles := seededCombatRepository(s.pool, ordinaryCombatSeed)
	start, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	// Live catalog edits must only take effect in the next encounter.
	mustExec(t, ctx, s, `UPDATE item_templates SET alacrity=0 WHERE code='jedi_consular_vendor_chest';
 UPDATE characters SET alacrity=0 WHERE id=2`)
	cast := combat.UseInput{CharacterID: 2, AbilityID: skill.ID, Key: "fast-attack"}
	used, err := battles.Use(ctx, actor, start.Battle.ID, cast)
	if err != nil || used.Battle.Status != combat.Active {
		t.Fatal(used, err)
	}
	if _, err := battles.Use(ctx, actor, start.Battle.ID, combat.UseInput{CharacterID: 2, AbilityID: preview.Abilities[0].ID, Key: "other-too-early"}); !errors.Is(err, ability.ErrGlobalCooldown) {
		t.Fatalf("different ability during the global cooldown: %v", err)
	}
	if _, err := battles.Use(ctx, actor, start.Battle.ID, combat.UseInput{CharacterID: 2, AbilityID: skill.ID, Key: "too-early"}); !errors.Is(err, ability.ErrCooldown) {
		t.Fatalf("second cast during its personal cooldown: %v", err)
	}
	view, err := battles.View(ctx, actor, start.Battle.ID, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	var castAt time.Time
	for _, event := range view.Events {
		if event.Sequence == used.EventSequence {
			castAt = event.OccurredAt
		}
	}
	if castAt.IsZero() {
		t.Fatal("missing cast event")
	}
	restarted := db.NewCombatRepository(s.pool)
	if replay, err := restarted.Use(ctx, actor, start.Battle.ID, cast); err != nil || !replay.Replayed {
		t.Fatal(replay, err)
	}
	checkDeadlines := func(wantGlobal int64) {
		t.Helper()
		list, err := abilities.List(ctx, actor, 2)
		if err != nil {
			t.Fatal(err)
		}
		personal, global := list.Abilities[1].ReadyAt, list.GlobalReadyAt
		if list.GlobalCooldownMS != wantGlobal || global == nil || global.Sub(castAt) != 1486*time.Millisecond ||
			personal == nil || personal.Sub(castAt) != 5941*time.Millisecond {
			t.Fatalf("GCD %d (want %d), cast at %v, stored deadlines %v / %v", list.GlobalCooldownMS, wantGlobal, castAt, global, personal)
		}
	}
	checkDeadlines(1486)
	if _, err := restarted.Retreat(ctx, actor, start.Battle.ID, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := gear.Change(ctx, actor, equipment.Change{CharacterID: 2, Slot: "chest", ExpectedRevision: worn.Revision}); err != nil {
		t.Fatal(err)
	}
	if err := auth.NewService(s.AuthRepository, auth.Options{}).Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	actor.SessionHash = auth.TokenDigest(sessionFor(t, ctx, s, actor.UserID, "b", time.Now().Add(time.Hour)))
	if _, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &in.CharacterID); err != nil {
		t.Fatal(err)
	}
	checkDeadlines(1500)
}

func TestLegacyBattleKeepsBaseCooldownsWithCurrentAlacrityGear(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	mustExec(t, ctx, s, `UPDATE characters SET alacrity=1284 WHERE id=2;
 INSERT INTO character_abilities(character_id,ability_id) SELECT 2,ability_id FROM class_abilities
 WHERE class_id=(SELECT class_id FROM characters WHERE id=2) ON CONFLICT DO NOTHING`)
	b := startBattle(t, ctx, s, actor, in).Battle
	rules, err := combat.RulesFor(b.NPC.Level, b.NPC.Rank)
	if err != nil {
		t.Fatal(err)
	}
	rules.HP = b.NPC.HP
	encoded, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO battle_executions(battle_id,rules,next_action_at,expires_at,created_at,roll_seed)
 VALUES($1,($2::jsonb - 'player_alacrity_percent') #- '{secondary,alacrity_percent}',$3,$4,$5,$6)`,
		b.ID, encoded, b.CreatedAt.Add(time.Minute), b.CreatedAt.Add(10*time.Minute), b.CreatedAt, ordinaryCombatSeed[:])
	abilities := db.NewAbilityRepository(s.pool)
	list, err := abilities.List(ctx, actor, 2)
	if err != nil || list.GlobalCooldownMS != 1500 || len(list.Abilities) != 2 || list.Abilities[1].EffectiveCooldownMS != 6000 {
		t.Fatalf("legacy loadout: %+v %v", list, err)
	}
	r := db.NewCombatRepository(s.pool)
	used, err := r.Use(ctx, actor, b.ID, combat.UseInput{CharacterID: 2, AbilityID: list.Abilities[1].ID, Key: "legacy-attack"})
	if err != nil {
		t.Fatal(err)
	}
	view, err := r.View(ctx, actor, b.ID, 2, 0)
	if err != nil || len(view.Events) != 1 || view.Events[0].Sequence != used.EventSequence {
		t.Fatal(view, err)
	}
	at := view.Events[0].OccurredAt
	list, err = abilities.List(ctx, actor, 2)
	if err != nil || list.GlobalReadyAt == nil || list.GlobalReadyAt.Sub(at) != 1500*time.Millisecond ||
		list.Abilities[1].ReadyAt == nil || list.Abilities[1].ReadyAt.Sub(at) != 6*time.Second {
		t.Fatalf("legacy deadlines: %+v %v", list, err)
	}
}
