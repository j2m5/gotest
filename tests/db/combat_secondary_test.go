package db_test

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/attributes"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/item"
)

const secondaryMigration = "20261116000100_combat_secondary"

// Draws1..20 avoid secondary outcomes for the baseline fixture ratings.
var ordinaryCombatSeed = [32]byte{0, 0, 2, 147}

func combatSeedFor(t *testing.T, outcome string) [32]byte {
	t.Helper()
	a, err := attributes.SecondaryFor(item.Stats{Mastery: 10})
	if err != nil {
		t.Fatal(err)
	}
	d, _ := attributes.SecondaryFor(item.Stats{})
	for i := uint32(0); i < 100000; i++ {
		var seed [32]byte
		binary.BigEndian.PutUint32(seed[:4], i)
		r, err := combat.ResolveAttack(15, 5, 0, a, d, combat.Roll(seed, 2, "hit"), combat.Roll(seed, 2, "quality"))
		if err == nil && r.Outcome == outcome {
			return seed
		}
	}
	t.Fatalf("cannot find seed for %s", outcome)
	return [32]byte{}
}

func seededCombatRepository(pool *pgxpool.Pool, seed [32]byte) *db.CombatRepository {
	return db.NewCombatRepository(pool).WithSeedSource(func() ([32]byte, error) { return seed, nil })
}

func TestSecondaryCombatOutcomesPersistAcrossRetries(t *testing.T) {
	for _, outcome := range []string{"hit", "critical", "dodged", "shielded"} {
		t.Run(outcome, func(t *testing.T) {
			s, ctx, actor, _, in := combatFixture(t)
			mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2;
 UPDATE characters SET hp_updated_at='2099-01-01',mp_updated_at='2099-01-01',resources_revision=resources_revision+1 WHERE id=2`)
			seed := combatSeedFor(t, outcome)
			r := seededCombatRepository(s.pool, seed)
			start, err := r.Start(ctx, actor, in)
			if err != nil {
				t.Fatal(err)
			}
			var rules []byte
			var stored []byte
			if err = s.pool.QueryRow(ctx, `SELECT rules,roll_seed FROM battle_executions WHERE battle_id=$1`, start.Battle.ID).Scan(&rules, &stored); err != nil || !reflect.DeepEqual(stored, seed[:]) {
				t.Fatal("missing seed", err)
			}
			var snapshot combat.Rules
			if err = json.Unmarshal(rules, &snapshot); err != nil || snapshot.Version != 4 {
				t.Fatal("rules", err)
			}
			abilityID := basicAbilityID(t, ctx, s, 2)
			inUse := combat.UseInput{CharacterID: 2, AbilityID: abilityID, Key: "secondary"}
			result, err := r.Use(ctx, actor, start.Battle.ID, inUse)
			if err != nil {
				t.Fatal(err)
			}
			view, err := r.View(ctx, actor, start.Battle.ID, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			event := view.Events[len(view.Events)-1]
			if event.Outcome != outcome || event.Kind != "player_ability" || result.Character.MPCurrent != 90 {
				t.Fatalf("outcome/cost: %+v %+v", event, result.Character)
			}
			if outcome == "dodged" && (event.Damage != 0 || result.Battle.NPC.HPCurrent != start.Battle.NPC.HP) {
				t.Fatal("dodge dealt damage")
			}
			if outcome == "shielded" && event.Absorbed == 0 {
				t.Fatal("shield absorbed nothing")
			}
			var ready bool
			if err = s.pool.QueryRow(ctx, `SELECT global_cooldown_ready_at>clock_timestamp() FROM characters WHERE id=2`).Scan(&ready); err != nil || !ready {
				t.Fatal("missing GCD", err)
			}
			before := characterStatsSnapshot(t, ctx, s)
			// Restart has no in-memory knowledge of the seed or command receipt.
			restarted := db.NewCombatRepository(s.pool)
			again, err := restarted.Use(ctx, actor, start.Battle.ID, inUse)
			if err != nil || !again.Replayed || again.EventSequence != result.EventSequence || before != characterStatsSnapshot(t, ctx, s) {
				t.Fatal("replay rerolled or spent twice", err)
			}
			view2, err := restarted.View(ctx, actor, start.Battle.ID, 2, 0)
			if err != nil || !reflect.DeepEqual(view.Events, view2.Events) {
				t.Fatal("persisted outcome changed", err)
			}
			_, err = s.pool.Exec(ctx, `UPDATE battle_executions SET roll_seed=decode(repeat('ff',32),'hex') WHERE battle_id=$1`, start.Battle.ID)
			if err == nil {
				t.Fatal("mutable seed")
			}
		})
	}
}

func TestSecondaryEntropyFailureRollsBackCombatStart(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	r := db.NewCombatRepository(s.pool).WithSeedSource(func() ([32]byte, error) { return [32]byte{}, errors.New("entropy unavailable") })
	if _, err := r.Start(ctx, actor, in); err == nil {
		t.Fatal("seed failure ignored")
	}
	var battles, executions int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM battles),(SELECT count(*) FROM battle_executions)`).Scan(&battles, &executions); err != nil || battles != 0 || executions != 0 {
		t.Fatalf("partial start: %d %d %v", battles, executions, err)
	}
	if _, err := db.NewCombatRepository(s.pool).Start(ctx, actor, in); err != nil {
		t.Fatal("failed start retained NPC", err)
	}
}

func TestSecondaryMigrationRoundTripPreservesLegacyData(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, secondaryMigration)
	actor := repositoryActor(t, ctx, s, 1, "legacy-secondary")
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1;
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2`)
	in := combat.StartInput{CharacterID: 2, LocationID: locationAt(t, ctx, s, "coruscant", 1), Key: "legacy-secondary"}
	if err := s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, in.LocationID).Scan(&in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	b := startBattle(t, ctx, s, actor, in).Battle
	rules, _ := combat.RulesFor(b.NPC.Level, b.NPC.Rank)
	rules.Version, rules.Secondary, rules.HP = 2, nil, b.NPC.HP
	encoded, _ := json.Marshal(rules)
	mustExec(t, ctx, s, `INSERT INTO battle_executions(battle_id,rules,next_action_at,expires_at,created_at) VALUES($1,$2,$3,$4,$5)`, b.ID, encoded, b.CreatedAt.Add(time.Minute), b.CreatedAt.Add(10*time.Minute), b.CreatedAt)
	before := characterStatsSnapshot(t, ctx, s)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, secondaryMigration+"."+direction+".sql")
		if before != characterStatsSnapshot(t, ctx, s) {
			t.Fatalf("%s changed characters", direction)
		}
	}
	executeMigration(t, ctx, s, battleLootMigration+".up.sql")
	executeMigration(t, ctx, s, merchantSalesMigration+".up.sql")
	executeMigration(t, ctx, s, startingLoadoutMigration+".up.sql")
	var abilityID int
	if err := s.pool.QueryRow(ctx, `SELECT ability_id FROM character_abilities WHERE character_id=2 LIMIT 1`).Scan(&abilityID); err != nil {
		t.Fatal(err)
	}
	r := db.NewCombatRepository(s.pool)
	if _, err := r.Use(ctx, actor, b.ID, combat.UseInput{CharacterID: 2, AbilityID: abilityID, Key: "after-upgrade"}); err != nil {
		t.Fatal(err)
	}
	view, err := r.View(ctx, actor, b.ID, 2, 0)
	if err != nil || len(view.Events) != 1 || view.Events[0].Outcome != "" || view.Events[0].Damage != attributes.MitigatedEffect(15, attributes.BonusDamage(10, 10), rules.ArmorRating) {
		t.Fatalf("Version2 changed: %+v %v", view, err)
	}
}

func TestSecondaryRollbackKeepsSeedAndOutcome(t *testing.T) {
	f := newExecutionFixture(t)
	mustExec(t, f.ctx, f.s, `UPDATE battle_executions SET next_action_at=clock_timestamp()+interval '1 minute' WHERE battle_id=$1`, f.battle.ID)
	mustExec(t, f.ctx, f.s, `CREATE FUNCTION test_secondary_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected failure'; END $$;
 CREATE TRIGGER test_secondary_failure BEFORE INSERT ON battle_commands FOR EACH ROW EXECUTE FUNCTION test_secondary_failure()`)
	before := characterStatsSnapshot(t, f.ctx, f.s)
	if _, err := f.cast("rollback-secondary"); err == nil {
		t.Fatal("failure not injected")
	}
	if before != characterStatsSnapshot(t, f.ctx, f.s) || len(f.view(t).Events) != 1 {
		t.Fatal("rollback changed resources or history")
	}
	var seed []byte
	if err := f.s.pool.QueryRow(f.ctx, `SELECT roll_seed FROM battle_executions WHERE battle_id=$1`, f.battle.ID).Scan(&seed); err != nil || !reflect.DeepEqual(seed, ordinaryCombatSeed[:]) {
		t.Fatal("rollback lost seed", err)
	}
	mustExec(t, f.ctx, f.s, `DROP TRIGGER test_secondary_failure ON battle_commands`)
	f.r = db.NewCombatRepository(f.s.pool)
	if _, err := f.cast("rollback-secondary"); err != nil {
		t.Fatal(err)
	}
	event := f.view(t).Events[1]
	if event.Outcome != "hit" || event.Sequence != 2 {
		t.Fatalf("rollback rerolled: %+v", event)
	}
}

func TestTypedBattleSeedConstraintAndDowngradeGuard(t *testing.T) {
	f := newExecutionFixture(t)
	_, err := f.s.pool.Exec(f.ctx, `INSERT INTO battle_executions(battle_id,rules,next_action_at,expires_at,created_at) SELECT battle_id,rules,next_action_at,expires_at,created_at FROM battle_executions WHERE battle_id=$1`, f.battle.ID)
	requireConstraint(t, err, "23514", "battle_executions_roll_seed_check")
	conn, err := f.s.pool.Acquire(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(f.ctx, migrationSQL(t, startingLoadoutMigration+".down.sql"))
	if err == nil || !strings.Contains(err.Error(), "cannot discard attack types") {
		t.Fatalf("unsafe downgrade: %v", err)
	}
	if _, err = conn.Exec(f.ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var size int
	if err = conn.QueryRow(f.ctx, `SELECT octet_length(roll_seed) FROM battle_executions WHERE battle_id=$1`, f.battle.ID).Scan(&size); err != nil || size != 32 {
		t.Fatal("lost seed", err)
	}
}
