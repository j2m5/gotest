package db_test

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/wallet"
	"gotest/internal/world"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMajorOrderMigrationHasNoOperationalRows(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var orders, victories int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM major_orders),(SELECT count(*) FROM major_order_victories)`).Scan(&orders, &victories); err != nil {
		t.Fatal(err)
	}
	if orders != 0 || victories != 0 {
		t.Fatalf("default migrations/seeds issued operations: %d/%d", orders, victories)
	}
}

func issueVictoryOrder(t *testing.T, s *testStorage, ctx context.Context, code string, characterID, locationID, goal int, starts, ends time.Time) int {
	t.Helper()
	var id int
	if err := s.pool.QueryRow(ctx, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
 SELECT $1,'Test major order',c.faction_id,l.planet_id,l.id,$4,$5,$6 FROM characters c CROSS JOIN locations l
 WHERE c.id=$2 AND l.id=$3 RETURNING id`, code, characterID, locationID, goal, starts, ends).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func majorOrderEncounter(t *testing.T, s *testStorage, ctx context.Context, characterID, locationID, spawnOffset int, key string) executionFixture {
	t.Helper()
	var userID, from, planet int
	if err := s.pool.QueryRow(ctx, `SELECT c.user_id,c.location_id,l.planet_id FROM characters c CROSS JOIN locations l WHERE c.id=$1 AND l.id=$2`, characterID, locationID).Scan(&userID, &from, &planet); err != nil {
		t.Fatal(err)
	}
	a := repositoryActor(t, ctx, s, userID, key)
	selected, err := db.NewCharacterRepository(s.pool).SetActive(ctx, a, &characterID)
	if err != nil {
		t.Fatal(err)
	}
	from = selected.LocationID
	moved, err := db.NewWorldRepository(s.pool).Travel(ctx, a, world.TravelInput{CharacterID: characterID, FromLocationID: from, PlanetID: planet})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Position.Location.ID != locationID {
		if _, err := db.NewWorldRepository(s.pool).Move(ctx, a, world.MoveInput{CharacterID: characterID, FromLocationID: moved.Position.Location.ID, LocationID: locationID}); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT $1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=$1 ON CONFLICT DO NOTHING`, characterID)
	f := executionFixture{s: s, ctx: ctx, actor: a, r: seededCombatRepository(s.pool, ordinaryCombatSeed), in: combat.StartInput{CharacterID: characterID, LocationID: locationID, Key: key}}
	f.abilityID = basicAbilityID(t, ctx, s, characterID)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	if err := s.pool.QueryRow(ctx, `SELECT sp.id FROM npc_spawns sp JOIN location_npcs n ON n.id=sp.location_npc_id WHERE n.location_id=$1 ORDER BY sp.id OFFSET $2 LIMIT 1`, locationID, spawnOffset).Scan(&f.in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	started, err := f.r.Start(ctx, a, f.in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = started.Battle
	return f
}

func assertMajorOrderOutcome(t *testing.T, s *testStorage, ctx context.Context, orderID, victories int, captured bool) {
	t.Helper()
	var count int
	var completed, owned bool
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM major_order_victories WHERE major_order_id=o.id),o.completed_at IS NOT NULL,COALESCE(p.controlling_faction_id=o.faction_id,false) FROM major_orders o JOIN planets p ON p.id=o.planet_id WHERE o.id=$1`, orderID).Scan(&count, &completed, &owned); err != nil {
		t.Fatal(err)
	}
	if count != victories || completed != captured || owned != captured {
		t.Fatalf("order outcome victories/completed/owned=%d/%v/%v; want %d/%v/%v", count, completed, owned, victories, captured, captured)
	}
}

func winMajorOrderEncounter(t *testing.T, f executionFixture, key string) {
	t.Helper()
	result, err := f.cast(key)
	if err != nil || result.Battle.Status != combat.Won {
		t.Fatalf("normal PvE victory: %+v, %v", result, err)
	}
	var xpReceipts, creditReceipts int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM character_experience_rewards WHERE character_id=$1 AND reward_key=$2),(SELECT count(*) FROM wallet_entries WHERE operation_key=$2 AND source='pve')`, f.in.CharacterID, "pve:"+strconv.FormatInt(f.battle.ID, 10)).Scan(&xpReceipts, &creditReceipts); err != nil {
		t.Fatal(err)
	}
	if xpReceipts != 1 || creditReceipts != 1 {
		t.Fatalf("ordinary win lost reward receipts: %d/%d", xpReceipts, creditReceipts)
	}
}

func TestMajorOrderVictoryCapturesAndReplaysOnce(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_capture", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "capture-start")
	winMajorOrderEncounter(t, f, "capture-win")
	assertMajorOrderOutcome(t, s, ctx, order, 1, true)
	nav, err := db.NewWorldRepository(s.pool).Navigation(ctx, f.actor, 1)
	if err != nil || nav.MajorOrder == nil || nav.MajorOrder.Status != "completed" || nav.MajorOrder.Victories != 1 {
		t.Fatalf("completed navigation outcome: %+v %v", nav, err)
	}
	// Exercise the same guarded archival operations used by log retention. The
	// receipt references durable execution history, never the deleted details.
	mustExec(t, ctx, s, `INSERT INTO battle_log_archives(battle_id,final_sequence) SELECT battle_id,event_sequence FROM battle_executions WHERE battle_id=$1`, f.battle.ID)
	mustExec(t, ctx, s, `DELETE FROM battle_events WHERE battle_id=$1 AND sequence<(SELECT final_sequence FROM battle_log_archives WHERE battle_id=$1)`, f.battle.ID)
	f.r = db.NewCombatRepository(s.pool)
	result, err := f.cast("capture-win")
	if err != nil || !result.Replayed {
		t.Fatalf("replay after restart: %+v %v", result, err)
	}
	assertMajorOrderOutcome(t, s, ctx, order, 1, true)
}

func TestMajorOrderParallelFinalBlowsCountFreshReceipts(t *testing.T) {
	for _, goal := range []int{1, 2} {
		t.Run(strconv.Itoa(goal), func(t *testing.T) { parallelMajorOrderFinalBlows(t, goal) })
	}
}

func parallelMajorOrderFinalBlows(t *testing.T, goal int) {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_parallel", 1, location, goal, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	// Separate accounts exercise planet/order synchronization instead of the account lock.
	mustExec(t, ctx, s, `UPDATE characters SET class_id=c.id,faction_id=c.faction_id,location_id=(SELECT location_id FROM characters WHERE id=1) FROM classes c WHERE characters.id=3 AND c.code='sith_warrior'`)
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "parallel-one")
	g := majorOrderEncounter(t, s, ctx, 3, location, 1, "parallel-two")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, encounter := range []executionFixture{f, g} {
		wg.Add(1)
		go func(f executionFixture) {
			defer wg.Done()
			result, err := f.cast("final-blow")
			if err == nil && result.Battle.Status != combat.Won {
				err = errors.New("concurrent battle did not win")
			}
			errs <- err
		}(encounter)
	}
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	assertMajorOrderOutcome(t, s, ctx, order, goal, true)
}

func TestMajorOrderWrongLocationPreservesNormalRewards(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	order := issueVictoryOrder(t, s, ctx, "test_wrong_location", 1, locationAt(t, ctx, s, "manaan", 1), 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, locationAt(t, ctx, s, "manaan", 2), 0, "wrong-location")
	winMajorOrderEncounter(t, f, "ordinary-win")
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
}

func TestMajorOrderDeadlineDoesNotCreditStartedBattle(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_deadline", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(500*time.Millisecond))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "deadline-start")
	mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,EXTRACT(EPOCH FROM ends_at-clock_timestamp())+0.01)) FROM major_orders WHERE id=$1`, order)
	winMajorOrderEncounter(t, f, "late-win")
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
}

func TestMajorOrderRewardFailureRollsBackProgressAndCapture(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_rollback", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "rollback-start")
	mustExec(t, ctx, s, `UPDATE wallets SET balance=$1 WHERE character_id=1 AND currency='credits'`, int64(math.MaxInt64))
	if _, err := f.cast("retry-win"); !errors.Is(err, wallet.ErrOverflow) {
		t.Fatalf("expected ordinary reward failure: %v", err)
	}
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
	if f.view(t).Battle.Status != combat.Active {
		t.Fatal("failed rewards committed victory")
	}
	mustExec(t, ctx, s, `UPDATE wallets SET balance=0 WHERE character_id=1 AND currency='credits'`)
	winMajorOrderEncounter(t, f, "retry-win")
	assertMajorOrderOutcome(t, s, ctx, order, 1, true)
}

func TestMajorOrderOtherFactionAndNonVictoryDoNotCount(t *testing.T) {
	for _, outcome := range []string{"other_faction", "retreat", "defeat"} {
		t.Run(outcome, func(t *testing.T) {
			s, ctx := characterTestStorage(t, true)
			location := locationAt(t, ctx, s, "manaan", 1)
			order := issueVictoryOrder(t, s, ctx, "test_empire", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
			characterID := 1
			if outcome == "other_faction" {
				// Republic may enter the same planet for its own different objective.
				issueVictoryOrder(t, s, ctx, "test_republic", 2, locationAt(t, ctx, s, "manaan", 2), 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
				characterID = 2
			}
			f := majorOrderEncounter(t, s, ctx, characterID, location, 0, "no-credit-start")
			switch outcome {
			case "other_faction":
				winMajorOrderEncounter(t, f, "republic-win")
			case "retreat":
				if _, err := f.r.Retreat(ctx, f.actor, f.battle.ID, characterID); err != nil {
					t.Fatal(err)
				}
			case "defeat":
				mustExec(t, ctx, s, `UPDATE characters SET hp_current=1,hp_updated_at=clock_timestamp(),hp_regen_remainder=0 WHERE id=$1`, characterID)
				f.due(t)
				if worked, err := f.r.ProcessDue(ctx); err != nil || !worked {
					t.Fatalf("due defeat: worked=%v %v", worked, err)
				}
				if f.view(t).Battle.Status != combat.Defeated {
					t.Fatal("NPC did not defeat character")
				}
			}
			assertMajorOrderOutcome(t, s, ctx, order, 0, false)
		})
	}
}

func TestMajorOrderLatestExpiredOrderSuppressesOlderObjective(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	old := issueVictoryOrder(t, s, ctx, "test_old", 1, location, 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "before-latest")
	latest := issueVictoryOrder(t, s, ctx, "test_latest", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(-time.Second))
	winMajorOrderEncounter(t, f, "superseded-win")
	assertMajorOrderOutcome(t, s, ctx, old, 0, false)
	assertMajorOrderOutcome(t, s, ctx, latest, 0, false)
}

func TestMajorOrderFactionIsSnapshotAtBattleStart(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_snapshot", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "snapshot-start")
	mustExec(t, ctx, s, `UPDATE characters SET class_id=c.id,faction_id=c.faction_id FROM classes c WHERE characters.id=1 AND c.code='jedi_consular'`)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT 1,ca.ability_id FROM characters c JOIN class_abilities ca ON ca.class_id=c.class_id WHERE c.id=1 ON CONFLICT DO NOTHING`)
	f.abilityID = basicAbilityID(t, ctx, s, 1)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	winMajorOrderEncounter(t, f, "snapshot-win")
	assertMajorOrderOutcome(t, s, ctx, order, 1, true)
}

func TestMajorOrderDowngradeProtectsIssuedHistory(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, "20261125000100_planet_invasions")
	issueVictoryOrder(t, s, ctx, "test_downgrade", 1, locationAt(t, ctx, s, "manaan", 1), 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, migrationSQL(t, "20261124000100_major_orders.down.sql"))
	if err == nil {
		t.Fatal("downgrade silently removed issued operation history")
	}
	var postgres *pgconn.PgError
	if !errors.As(err, &postgres) || postgres.Code != "P0001" || !strings.Contains(postgres.Message, "cannot remove major order history") {
		t.Fatalf("downgrade failed for an unrelated reason: %v", err)
	}
	if _, err := conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM major_orders`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("rejected downgrade lost orders: %d %v", count, err)
	}
}

func TestMajorOrderEmptyDowngradeUpgradePreservesWorld(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, "20261125000100_planet_invasions")
	var before, after string
	query := `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM planets p),(SELECT jsonb_agg(to_jsonb(c) ORDER BY id) FROM characters c))::text`
	if err := s.pool.QueryRow(ctx, query).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"down", "up"} {
		executeMigration(t, ctx, s, "20261124000100_major_orders."+direction+".sql")
	}
	if err := s.pool.QueryRow(ctx, query).Scan(&after); err != nil || before != after {
		t.Fatalf("empty roundtrip changed world/player state: %v", err)
	}
}

func TestMajorOrderBattleStartedBeforeOrderDoesNotCount(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE code='manaan'`)
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "pre-order-start")
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=NULL WHERE code='manaan'`)
	order := issueVictoryOrder(t, s, ctx, "test_new_order", 1, location, 1, time.Now(), time.Now().Add(time.Hour))
	winMajorOrderEncounter(t, f, "pre-order-win")
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
}

func TestMajorOrderWorkerTimeoutDoesNotCount(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_timeout", 1, location, 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "timeout-source")
	if _, err := f.r.Retreat(ctx, f.actor, f.battle.ID, 1); err != nil {
		t.Fatal(err)
	}
	// Persist an offline active encounter using the same guarded historical
	// fixture pattern as the executor restart tests. No outcome is fabricated;
	// the real worker catches up its attacks and reaches the ten minute timeout.
	var historical int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO battles(character_id,npc_spawn_id,location_id,start_key,npc_template_id,npc_name,npc_level,npc_rank,npc_hp,npc_hp_current,created_at)
 SELECT character_id,npc_spawn_id,location_id,'timeout-historical',npc_template_id,npc_name,npc_level,npc_rank,npc_hp,npc_hp,clock_timestamp()-interval '11 minutes' FROM battles WHERE id=$1 RETURNING id`, f.battle.ID).Scan(&historical); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `INSERT INTO battle_executions(battle_id,rules,next_action_at,expires_at,created_at,roll_seed)
 SELECT b.id,e.rules,b.created_at+interval '2 seconds',b.created_at+interval '10 minutes',b.created_at,e.roll_seed FROM battles b CROSS JOIN battle_executions e WHERE b.id=$1 AND e.battle_id=$2`, historical, f.battle.ID)
	mustExec(t, ctx, s, `UPDATE characters SET hp=100000,hp_current=100000 WHERE id=1`)
	if worked, err := db.NewCombatRepository(s.pool).ProcessDue(ctx); err != nil || !worked {
		t.Fatalf("offline timeout: %v %v", worked, err)
	}
	var status combat.Status
	if err := s.pool.QueryRow(ctx, `SELECT status FROM battles WHERE id=$1`, historical).Scan(&status); err != nil || status != combat.Expired {
		t.Fatalf("historical timeout status: %s %v", status, err)
	}
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
}

func TestMajorOrderLaterIssuanceDoesNotRewriteCreditedVictory(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_before_issuance", 1, location, 2, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "issuance-race")
	// Publish the next order after the receipt was selected and inserted but
	// before deferred outcome validation. This deterministically reproduces the
	// visibility change caused by a concurrent issuer committing at that point.
	mustExec(t, ctx, s, `CREATE FUNCTION issue_after_test_receipt() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN
   INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
   SELECT 'test_after_issuance','Next order',o.faction_id,l.planet_id,l.id,2,NEW.created_at-interval '1 microsecond',NEW.created_at+interval '1 hour'
   FROM major_orders o CROSS JOIN locations l JOIN planets p ON p.id=l.planet_id
   WHERE o.id=NEW.major_order_id AND p.code='tatooine' AND l.position=1;
   RETURN NEW;
 END $$;
 CREATE TRIGGER issue_after_test_receipt AFTER INSERT ON major_order_victories FOR EACH ROW EXECUTE FUNCTION issue_after_test_receipt()`)
	winMajorOrderEncounter(t, f, "issued-after-credit")
	assertMajorOrderOutcome(t, s, ctx, order, 1, false)
}

func TestMajorOrderOwnershipRecheckedAfterBattleStarts(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_owner_changed", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "owner-start")
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=2) WHERE id=(SELECT planet_id FROM locations WHERE id=$1)`, location)
	winMajorOrderEncounter(t, f, "ordinary-win")
	assertMajorOrderOutcome(t, s, ctx, order, 0, false)
}

func TestMajorOrderUnrelatedOrderLockDoesNotBlockOrdinaryWin(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	order := issueVictoryOrder(t, s, ctx, "test_unrelated", 1, locationAt(t, ctx, s, "manaan", 1), 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	f := majorOrderEncounter(t, s, ctx, 1, locationAt(t, ctx, s, "dromund_kaas", 1), 0, "ordinary-start")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT id FROM major_orders WHERE id=$1 FOR UPDATE`, order); err != nil {
		t.Fatal(err)
	}
	quick, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	f.ctx = quick
	winMajorOrderEncounter(t, f, "unrelated-win")
}

func TestMajorOrderMigrationProtectsTargetsAndHistory(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	location := locationAt(t, ctx, s, "manaan", 1)
	order := issueVictoryOrder(t, s, ctx, "test_guards", 1, location, 1, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	for _, query := range []string{
		`UPDATE major_orders SET required_victories=2 WHERE id=$1`,
		`UPDATE major_orders SET ends_at=ends_at+interval '1 day' WHERE id=$1`,
		`UPDATE major_orders SET completed_at=clock_timestamp() WHERE id=$1`,
		`DELETE FROM major_orders WHERE id=$1`,
	} {
		_, err := s.pool.Exec(ctx, query, order)
		var postgres *pgconn.PgError
		if !errors.As(err, &postgres) || postgres.Code != "23514" {
			t.Fatalf("invalid order history allowed: %s: %v", query, err)
		}
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
 SELECT 'bad_core','Core',c.faction_id,l.planet_id,l.id,1,clock_timestamp(),clock_timestamp()+interval '1 hour' FROM characters c JOIN locations l ON l.id=c.location_id WHERE c.id=1`)
	var postgres *pgconn.PgError
	if !errors.As(err, &postgres) || postgres.Code != "23514" {
		t.Fatalf("core order was accepted: %v", err)
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO major_orders(code,title,faction_id,planet_id,location_id,required_victories,starts_at,ends_at)
 SELECT 'bad_location','Mismatch',faction_id,planet_id,(SELECT id FROM locations WHERE planet_id<>o.planet_id LIMIT 1),1,starts_at,ends_at FROM major_orders o WHERE id=$1`, order)
	wantForeignKey(t, err)
	f := majorOrderEncounter(t, s, ctx, 1, location, 0, "history-start")
	_, err = s.pool.Exec(ctx, `INSERT INTO major_order_victories(battle_id,major_order_id,created_at) VALUES($1,$2,clock_timestamp())`, f.battle.ID, order)
	if !errors.As(err, &postgres) || postgres.Code != "23514" {
		t.Fatalf("active battle receipt accepted: %v", err)
	}
	winMajorOrderEncounter(t, f, "history-win")
	for _, query := range []string{`DELETE FROM major_order_victories WHERE major_order_id=$1`, `UPDATE major_order_victories SET created_at=created_at+interval '1 second' WHERE major_order_id=$1`} {
		_, err = s.pool.Exec(ctx, query, order)
		if !errors.As(err, &postgres) || postgres.Code != "23514" {
			t.Fatalf("durable receipt changed: %v", err)
		}
	}
}
