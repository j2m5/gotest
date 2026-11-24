package db_test

import (
	"errors"
	"testing"
	"time"

	"gotest/internal/ability"
	"gotest/internal/attributes"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/progression"
)

func rankCombatFixture(t *testing.T, level int) executionFixture {
	t.Helper()
	f := newExecutionFixture(t)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET level=$1,experience=(SELECT experience_required FROM levels WHERE level=$1),
 hp_updated_at='2099-01-01',mp_updated_at='2099-01-01' WHERE id=$2`, level, f.in.CharacterID)
	// Keep the encounter idle while exercising successive player commands.
	mustExec(t, f.ctx, f.s, `UPDATE battle_executions SET next_action_at=clock_timestamp()+interval '1 hour' WHERE battle_id=$1`, f.battle.ID)
	if err := f.s.pool.QueryRow(f.ctx, `SELECT ability_id FROM character_abilities
 WHERE character_id=$1 AND ability_id<>$2`, f.in.CharacterID, f.abilityID).Scan(&f.abilityID); err != nil {
		t.Fatal(err)
	}
	return f
}

func rankCombatLoadout(t *testing.T, f executionFixture, damage, cost int) ability.Owned {
	t.Helper()
	l, err := db.NewAbilityRepository(f.s.pool).List(f.ctx, f.actor, f.in.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Abilities) != 2 || l.GlobalCooldownMS != 1500 {
		t.Fatalf("loadout identity/GCD changed: %+v", l)
	}
	var special ability.Owned
	for _, a := range l.Abilities {
		if a.ID == f.abilityID {
			special = a
		} else if a.Rank != 1 || a.Damage != 15 || a.MPCost != 10 {
			t.Fatalf("basic attack changed with level: %+v", a)
		}
	}
	wantRank := 1
	if l.Character.Level >= 20 {
		wantRank = 2
	}
	if special.ID != f.abilityID || special.Rank != wantRank || special.Damage != damage || special.MPCost != cost || special.CooldownMS != 6000 || special.EffectiveCooldownMS != 6000 {
		t.Fatalf("resolved special = %+v; want damage=%d cost=%d cooldown=6000", special, damage, cost)
	}
	return special
}

func TestAbilityRankLevelGainPreservesLearnedAbilityAndCooldown(t *testing.T) {
	f := rankCombatFixture(t, 19)
	before := rankCombatLoadout(t, f, 24, 16)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET mp_current=12 WHERE id=$1`, f.in.CharacterID)
	if _, err := f.cast("level19-too-cheap"); !errors.Is(err, character.ErrInsufficientEnergy) {
		t.Fatalf("level 19 special accepted rank 2 cost: %v", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE characters SET mp_current=16 WHERE id=$1`, f.in.CharacterID)
	if _, err := f.cast("level19-special"); err != nil {
		t.Fatal(err)
	}
	// Preserve an unexpired cooldown across the real experience grant. The long
	// deadline keeps this assertion independent of test machine speed.
	mustExec(t, f.ctx, f.s, `UPDATE character_abilities SET ready_at='2099-01-01' WHERE character_id=$1 AND ability_id=$2`, f.in.CharacterID, f.abilityID)
	const learnedState = `SELECT jsonb_build_array(c.global_cooldown_ready_at,
		(SELECT jsonb_agg(to_jsonb(ca) ORDER BY ability_id) FROM character_abilities ca WHERE ca.character_id=c.id)
	)::text FROM characters c WHERE c.id=$1`
	var learnedBefore string
	if err := f.s.pool.QueryRow(f.ctx, learnedState, f.in.CharacterID).Scan(&learnedBefore); err != nil {
		t.Fatal(err)
	}
	var remaining int64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT experience_required FROM levels WHERE level=20)-experience FROM characters WHERE id=$1`, f.in.CharacterID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	result, err := db.NewProgressionRepository(f.s.pool).Grant(f.ctx, progression.Reward{CharacterID: f.in.CharacterID, Key: "quest:rank20", Experience: remaining})
	if err != nil || result.Change.Before.Level != 19 || result.Change.After.Level != 20 {
		t.Fatalf("level gain: %+v %v", result, err)
	}
	var learnedAfter string
	if err := f.s.pool.QueryRow(f.ctx, learnedState, f.in.CharacterID).Scan(&learnedAfter); err != nil {
		t.Fatal(err)
	}
	if learnedAfter != learnedBefore {
		t.Fatal("level gain replaced learned abilities or their persisted cooldowns")
	}
	after := rankCombatLoadout(t, f, 34, 12)
	if after.Code != before.Code || after.Name != before.Name || after.AttackType != before.AttackType || after.ReadyAt == nil || after.ReadyAt.Year() != 2099 || after.Availability != ability.Cooldown {
		t.Fatalf("rank upgrade lost identity or cooldown: before=%+v after=%+v", before, after)
	}
	if _, err := f.cast("level20-still-cooling"); !errors.Is(err, ability.ErrCooldown) {
		t.Fatalf("rank upgrade reset cooldown: %v", err)
	}
}

func TestAbilityRank20RealCombatUsesResolvedDamageAndCost(t *testing.T) {
	f := rankCombatFixture(t, 20)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET mp_current=11 WHERE id=$1`, f.in.CharacterID)
	before := characterStatsSnapshot(t, f.ctx, f.s)
	if _, err := f.cast("rank20-energy11"); !errors.Is(err, character.ErrInsufficientEnergy) {
		t.Fatalf("11 energy must reject rank 2: %v", err)
	}
	if characterStatsSnapshot(t, f.ctx, f.s) != before {
		t.Fatal("rejected rank 2 cast changed resources or cooldowns")
	}
	if a := rankCombatLoadout(t, f, 34, 12); a.Availability != ability.InsufficientEnergy {
		t.Fatalf("11 energy loadout readiness=%s", a.Availability)
	}
	mustExec(t, f.ctx, f.s, `UPDATE characters SET mp_current=12 WHERE id=$1`, f.in.CharacterID)
	if a := rankCombatLoadout(t, f, 34, 12); a.Availability != ability.Ready {
		t.Fatalf("12 energy loadout readiness=%s", a.Availability)
	}
	hpBefore := f.view(t).Battle.NPC.HPCurrent
	used, err := f.cast("rank20-energy12")
	if err != nil {
		t.Fatalf("12 energy must accept rank 2: %v", err)
	}
	if used.Character.MPCurrent != 0 {
		t.Fatalf("rank 2 energy remaining=%d; want 0", used.Character.MPCurrent)
	}
	v := f.view(t)
	event := v.Events[len(v.Events)-1]
	rules, err := combat.RulesFor(f.battle.NPC.Level, f.battle.NPC.Rank)
	if err != nil {
		t.Fatal(err)
	}
	wantDamage := attributes.MitigatedEffect(34, attributes.BonusDamage(10, 10), rules.ArmorRating)
	if event.Kind != "player_ability" || event.Outcome != "hit" || event.Damage != wantDamage || hpBefore-used.Battle.NPC.HPCurrent != wantDamage {
		t.Fatalf("rank 2 combat event=%+v HP loss=%d; want damage=%d", event, hpBefore-used.Battle.NPC.HPCurrent, wantDamage)
	}
	var commandAbility int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT ability_id FROM battle_commands WHERE battle_id=$1 AND command_key='rank20-energy12'`, f.battle.ID).Scan(&commandAbility); err != nil || commandAbility != f.abilityID {
		t.Fatalf("rank 2 command ability=%d; want %d: %v", commandAbility, f.abilityID, err)
	}
	var ready, global time.Time
	if err := f.s.pool.QueryRow(f.ctx, `SELECT ca.ready_at,c.global_cooldown_ready_at FROM character_abilities ca JOIN characters c ON c.id=ca.character_id WHERE ca.character_id=$1 AND ca.ability_id=$2`, f.in.CharacterID, f.abilityID).Scan(&ready, &global); err != nil {
		t.Fatal(err)
	}
	if ready.Sub(event.OccurredAt) != 6*time.Second || global.Sub(event.OccurredAt) != 1500*time.Millisecond {
		t.Fatalf("rank 2 timers: cooldown=%v GCD=%v", ready.Sub(event.OccurredAt), global.Sub(event.OccurredAt))
	}
}
