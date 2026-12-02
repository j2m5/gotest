package db_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/outpost"
)

func TestOutpostGuardStartPreservesAssaultStamp(t *testing.T) {
	var in combat.StartInput
	if err := json.Unmarshal([]byte(`{"outpost_assault_key":"order:7/2"}`), &in); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(in)
	if err != nil || !strings.Contains(string(raw), `"outpost_assault_key":"order:7/2"`) {
		t.Fatalf("round stamp discarded: %s %v", raw, err)
	}
}

func TestOutpostGuardFrontClosureStopsPlayerAndWorker(t *testing.T) {
	for _, worker := range []bool{false, true} {
		t.Run(fmt.Sprint(worker), func(t *testing.T) {
			f, _ := outpostGuardFixture(t)
			result, err := f.r.Start(f.ctx, f.actor, f.in)
			if err != nil {
				t.Fatal(err)
			}
			f.battle = result.Battle
			mustExec(t, f.ctx, f.s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE id=(SELECT planet_id FROM locations WHERE id=$1)`, f.in.LocationID)
			if worker {
				f.due(t)
				if worked, err := f.r.ProcessDue(f.ctx); err != nil || !worked {
					t.Fatal("worker did not report committed surrender", worked, err)
				}
			} else if _, err = f.cast("front-closed"); !errors.Is(err, combat.ErrFinished) {
				t.Fatal(err)
			}
			v := f.view(t)
			if v.Battle.Status != combat.Status("operation_ended") || v.NextActionAt != nil || len(v.Events) != 2 || v.Events[1].Kind != "operation_ended" {
				t.Fatalf("stale battle: %+v events=%+v", v.Battle, v.Events)
			}
			var damage, paid int
			if err = f.s.pool.QueryRow(f.ctx, `SELECT (SELECT damage FROM outpost_guard_battles WHERE battle_id=$1),(SELECT count(*) FROM wallet_entries WHERE source='pve')`, f.battle.ID).Scan(&damage, &paid); err != nil || damage != 0 || paid != 0 {
				t.Fatal(damage, paid, err)
			}
		})
	}
}

func TestOutpostGuardNewOperationResetsSlotDespitePVECooldown(t *testing.T) {
	f, id := outpostGuardFixture(t)
	result, err := f.r.Start(f.ctx, f.actor, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	if _, err = f.cast("win"); err != nil {
		t.Fatal(err)
	}
	issueVictoryOrder(t, f.s, f.ctx, "next_guard_order", 1, f.in.LocationID, 99, time.Now().Add(-30*time.Minute), time.Now().Add(time.Hour))
	list, err := db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 1, f.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, instance := range list.NPCs {
		if instance.ID == f.in.NPCSpawnID {
			found = true
			f.in.OutpostAssaultKey = instance.OutpostAssaultKey
		}
	}
	if !found || f.in.OutpostAssaultKey == "" {
		t.Fatal("new epoch guard hidden by ordinary cooldown", id)
	}
	f.in.Key = "next-epoch"
	if _, err = f.r.Start(f.ctx, f.actor, f.in); err != nil {
		t.Fatal(err)
	}
}

func TestOutpostGuardCatalogFiltersOwnerAndOperationFaction(t *testing.T) {
	f, id := outpostGuardFixture(t)
	visible := func() bool {
		t.Helper()
		list, err := db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, 1, f.in.LocationID)
		if err != nil {
			t.Fatal(err)
		}
		for _, instance := range list.NPCs {
			if instance.ID == f.in.NPCSpawnID {
				if instance.OutpostAssaultKey != f.in.OutpostAssaultKey {
					t.Fatal("wrong catalog round stamp")
				}
				return true
			}
		}
		return false
	}
	if !visible() {
		t.Fatal("neutral enemy guard missing")
	}
	mustExec(t, f.ctx, f.s, `UPDATE outpost_garrisons SET faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE outpost_id=$1`, id)
	if visible() {
		t.Fatal("wrong owner garrison visible")
	}
	if _, err := f.r.Start(f.ctx, f.actor, f.in); !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatal("wrong owner start", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE outpost_garrisons SET faction_id=NULL WHERE outpost_id=$1`, id)
	issueVictoryOrder(t, f.s, f.ctx, "opponent_guard_order", 2, f.in.LocationID, 99, time.Now().Add(-30*time.Minute), time.Now().Add(time.Hour))
	if visible() {
		t.Fatal("another faction's operation exposes guards")
	}
	if err := f.s.pool.QueryRow(f.ctx, `SELECT assault_key FROM outpost_fronts WHERE outpost_id=$1`, id).Scan(&f.in.OutpostAssaultKey); err != nil {
		t.Fatal(err)
	}
	if _, err := f.r.Start(f.ctx, f.actor, f.in); !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatal("nonparticipant start", err)
	}
}

func TestOutpostGuardDoesNotRetargetHistoricalOrdinaryBattle(t *testing.T) {
	f := newExecutionFixture(t)
	mustExec(t, f.ctx, f.s, `UPDATE location_npcs SET code='outpost_renamed_later' WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, f.in.NPCSpawnID)
	if _, err := f.r.Start(f.ctx, f.actor, f.in); err != nil {
		t.Fatal("ordinary replay reclassified", err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	if result, err := f.cast("ordinary-win"); err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
}

func TestOutpostGuardCaptureSurrendersWithContribution(t *testing.T) {
	f, id := outpostGuardFixture(t)
	result, err := f.r.Start(f.ctx, f.actor, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	hit, err := f.cast("guard-damage")
	if err != nil || hit.Battle.Status != combat.Active {
		t.Fatal(hit, err)
	}
	mustExec(t, f.ctx, f.s, `INSERT INTO characters(user_id,faction_id,class_id,name,location_id) SELECT 2,faction_id,class_id,'Capture ally',location_id FROM characters WHERE id=1`)
	var ally int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT id FROM characters WHERE name='Capture ally'`).Scan(&ally); err != nil {
		t.Fatal(err)
	}
	actor := repositoryActor(t, f.ctx, f.s, 2, "capture-ally")
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=$1 WHERE id=2`, ally)
	r := db.NewOutpostRepository(f.s.pool)
	for n := 0; n < 10; n++ {
		mustExec(t, f.ctx, f.s, `UPDATE characters SET global_cooldown_ready_at=NULL WHERE id=$1`, ally)
		captured, err := r.Strike(f.ctx, actor, outpost.StrikeInput{CharacterID: ally, OutpostID: id, AssaultKey: f.in.OutpostAssaultKey, Key: fmt.Sprintf("capture-%d", n)})
		if err != nil {
			t.Fatal(err)
		}
		if captured.Captured {
			break
		}
		if n == 9 {
			t.Fatal("did not capture")
		}
	}
	v := f.view(t)
	if v.Battle.Status != combat.Surrendered || v.NextActionAt != nil || v.Events[len(v.Events)-1].Kind != "surrendered" {
		t.Fatalf("not surrendered: %+v", v)
	}
	var damage, paid, count int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT (SELECT damage FROM outpost_rewards WHERE character_id=1),(SELECT count(*) FROM wallet_entries WHERE source='pve'),(SELECT count(*) FROM outpost_rewards)`).Scan(&damage, &paid, &count); err != nil {
		t.Fatal(err)
	}
	if damage != f.battle.NPC.HP-hit.Battle.NPC.HPCurrent || damage <= 0 || paid != 0 || count != 2 {
		t.Fatal(damage, paid, count)
	}
	if _, err = f.cast("late"); !errors.Is(err, combat.ErrFinished) {
		t.Fatal(err)
	}
}

func TestOutpostGuardFinalHitRacesCapture(t *testing.T) {
	f, id := outpostGuardFixture(t)
	mustExec(t, f.ctx, f.s, `UPDATE outposts SET max_hp=1 WHERE id=$1`, id)
	result, err := f.r.Start(f.ctx, f.actor, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	mustExec(t, f.ctx, f.s, `INSERT INTO characters(user_id,faction_id,class_id,name,location_id) SELECT 2,faction_id,class_id,'Racing ally',location_id FROM characters WHERE id=1`)
	var ally int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT id FROM characters WHERE name='Racing ally'`).Scan(&ally); err != nil {
		t.Fatal(err)
	}
	actor := repositoryActor(t, f.ctx, f.s, 2, "race-ally")
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=$1 WHERE id=2`, ally)
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Go(func() {
		<-start
		_, err := f.cast("lethal")
		if errors.Is(err, combat.ErrFinished) {
			err = nil
		}
		errs <- err
	})
	wg.Go(func() {
		<-start
		_, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, actor, outpost.StrikeInput{CharacterID: ally, OutpostID: id, AssaultKey: f.in.OutpostAssaultKey, Key: "capture"})
		errs <- err
	})
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	v := f.view(t)
	var paid, damage int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM wallet_entries WHERE source='pve'),(SELECT damage FROM outpost_guard_battles WHERE battle_id=$1)`, f.battle.ID).Scan(&paid, &damage); err != nil {
		t.Fatal(err)
	}
	switch v.Battle.Status {
	case combat.Won:
		if paid != 1 || damage != f.battle.NPC.HP {
			t.Fatal(paid, damage)
		}
	case combat.Surrendered:
		if paid != 0 || damage != 0 {
			t.Fatal(paid, damage)
		}
	default:
		t.Fatal(v.Battle.Status)
	}
}

func outpostGuardFixture(t *testing.T) (executionFixture, int) {
	return outpostGuardFixtureUntil(t, time.Hour)
}

func outpostGuardFixtureUntil(t *testing.T, duration time.Duration) (executionFixture, int) {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	issueVictoryOrder(t, s, ctx, "guard_test", 1, location, 99, time.Now().Add(-time.Hour), time.Now().Add(duration))
	actor := repositoryActor(t, ctx, s, 1, "outpost-guard")
	mustExec(t, ctx, s, `UPDATE users SET character_id=1 WHERE id=1`)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=1`, location)
	var outpostID, spawn int
	if err := s.pool.QueryRow(ctx, `INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits) VALUES($1,'test_guard','Guard test','easy',60,2,15,5) RETURNING id`, location).Scan(&outpostID); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, location).Scan(&spawn); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE location_npcs SET code='outpost_test_guard' WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, spawn)
	mustExec(t, ctx, s, `INSERT INTO outpost_garrisons(outpost_id,faction_id,location_npc_id) SELECT $1,NULL,location_npc_id FROM npc_spawns WHERE id=$2`, outpostID, spawn)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT 1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=1 ON CONFLICT DO NOTHING`)
	f := executionFixture{s: s, ctx: ctx, actor: actor, r: seededCombatRepository(s.pool, ordinaryCombatSeed), in: combat.StartInput{CharacterID: 1, LocationID: location, NPCSpawnID: spawn, Key: "guard-start"}}
	f.abilityID = basicAbilityID(t, ctx, s, 1)
	var stamp string
	if err := s.pool.QueryRow(ctx, `SELECT assault_key FROM outpost_fronts WHERE outpost_id=$1`, outpostID).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(map[string]string{"outpost_assault_key": stamp})
	if err := json.Unmarshal(encoded, &f.in); err != nil {
		t.Fatal(err)
	}
	return f, outpostID
}

func TestOutpostGuardQueuedAbilityCannotCrossOperationDeadline(t *testing.T) {
	f, _ := outpostGuardFixtureUntil(t, time.Second)
	result, err := f.r.Start(f.ctx, f.actor, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	tx, err := f.s.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(f.ctx)
	var pid int
	if err = tx.QueryRow(f.ctx, `SELECT pg_backend_pid() FROM character_abilities WHERE character_id=$1 AND ability_id=$2 FOR UPDATE`, f.in.CharacterID, f.abilityID).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := f.cast("queued-deadline"); done <- err }()
	awaitResetUserLock(t, f.ctx, f.s, pid, done)
	if _, err = tx.Exec(f.ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='guard_test'`); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(f.ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, combat.ErrFinished) {
		t.Fatalf("queued expired guard cast: %v", err)
	}
	v := f.view(t)
	if v.Battle.Status != combat.Status("operation_ended") || len(v.Events) != 2 {
		t.Fatalf("effects after expiry: %+v", v.Events)
	}
}

func TestOutpostGuardQueuedSnapshotCannotCrossOperationDeadline(t *testing.T) {
	for _, worker := range []bool{false, true} {
		t.Run(fmt.Sprint(worker), func(t *testing.T) {
			f, _ := outpostGuardFixtureUntil(t, time.Second)
			result, err := f.r.Start(f.ctx, f.actor, f.in)
			if err != nil {
				t.Fatal(err)
			}
			f.battle = result.Battle
			f.due(t)
			tx, err := f.s.pool.Begin(f.ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(f.ctx)
			if _, err = tx.Exec(f.ctx, `LOCK TABLE item_templates IN ACCESS EXCLUSIVE MODE`); err != nil {
				t.Fatal(err)
			}
			var pid int
			if err = tx.QueryRow(f.ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				var err error
				if worker {
					_, err = f.r.ProcessDue(f.ctx)
				} else {
					_, err = f.r.Retreat(f.ctx, f.actor, f.battle.ID, f.in.CharacterID)
				}
				done <- err
			}()
			awaitResetUserLock(t, f.ctx, f.s, pid, done)
			if _, err = tx.Exec(f.ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='guard_test'`); err != nil {
				t.Fatal(err)
			}
			if err = tx.Commit(f.ctx); err != nil {
				t.Fatal(err)
			}
			if err = <-done; err != nil {
				t.Fatal(err)
			}
			v := f.view(t)
			if v.Battle.Status != combat.Status("operation_ended") || len(v.Events) != 2 || v.Events[1].Kind != "operation_ended" {
				t.Fatalf("effects after operation expiry: status=%s events=%+v", v.Battle.Status, v.Events)
			}
		})
	}
}

func TestOutpostGuardRequiresRoundStamp(t *testing.T) {
	f, _ := outpostGuardFixture(t)
	in := combat.StartInput{CharacterID: f.in.CharacterID, LocationID: f.in.LocationID, NPCSpawnID: f.in.NPCSpawnID, Key: "missing-stamp"}
	if _, err := f.r.Start(f.ctx, f.actor, in); !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatalf("unstamped guard start: %v", err)
	}
}

func TestOutpostGuardVictoryPaysPVEAndRetiresSlot(t *testing.T) {
	f, _ := outpostGuardFixture(t)
	result, err := f.r.Start(f.ctx, f.actor, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	result, err = f.cast("win-guard")
	if err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
	var damage, credits, orderWins int64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT damage FROM outpost_guard_battles WHERE battle_id=$1),(SELECT count(*) FROM wallet_entries WHERE source='pve'),(SELECT count(*) FROM major_order_victories)`, f.battle.ID).Scan(&damage, &credits, &orderWins); err != nil {
		t.Fatal(err)
	}
	if damage != int64(f.battle.NPC.HP) || credits != 1 || orderWins != 0 {
		t.Fatalf("damage/pve/order %d/%d/%d", damage, credits, orderWins)
	}
	mustExec(t, f.ctx, f.s, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, f.in.NPCSpawnID)
	list, err := db.NewNPCRepository(f.s.pool).List(f.ctx, f.actor, f.in.CharacterID, f.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	for _, instance := range list.NPCs {
		if instance.ID == f.in.NPCSpawnID {
			t.Fatal("fallen guard returned after normal respawn")
		}
	}
	f.in.Key = "dead-slot"
	if _, err := f.r.Start(f.ctx, f.actor, f.in); !errors.Is(err, combat.ErrNPCUnavailable) {
		t.Fatalf("dead guard restart: %v", err)
	}
}
