package db_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gotest/internal/combat"
	"gotest/internal/db"
)

const battleLootMigration = "20261116000200_battle_loot"

func TestCombatLootMigrationPreservesLegacyEncounters(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, battleLootMigration)
	actor := repositoryActor(t, ctx, s, 1, "legacy-loot")
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1;
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2;
 UPDATE abilities SET damage=10000 WHERE id IN (SELECT ability_id FROM character_abilities WHERE character_id=2)`)
	in := combat.StartInput{CharacterID: 2, LocationID: locationAt(t, ctx, s, "coruscant", 1), Key: "legacy-loot"}
	if err := s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, in.LocationID).Scan(&in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	b := startBattle(t, ctx, s, actor, in).Battle
	rules, _ := combat.RulesFor(b.NPC.Level, b.NPC.Rank)
	rules.Version, rules.HP = 3, b.NPC.HP
	for i := range rules.Pattern {
		rules.Pattern[i].AttackType = ""
	}
	encoded, _ := json.Marshal(rules)
	mustExec(t, ctx, s, `INSERT INTO battle_executions(battle_id,rules,next_action_at,expires_at,created_at,roll_seed) VALUES($1,$2,$3,$4,$5,$6)`, b.ID, encoded, b.CreatedAt.Add(time.Minute), b.CreatedAt.Add(10*time.Minute), b.CreatedAt, ordinaryCombatSeed[:])
	// This database still has a genuine v3 execution and the v3 schema.
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err = conn.Exec(ctx, migrationSQL(t, secondaryMigration+".down.sql")); err == nil || !strings.Contains(err.Error(), "cannot discard seeds") {
		t.Fatalf("unsafe v3 downgrade: %v", err)
	}
	if _, err = conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	const state = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM characters t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallets t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM character_items t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM battles t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY battle_id) FROM battle_executions t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, state).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, battleLootMigration+"."+direction+".sql")
		if err := s.pool.QueryRow(ctx, state).Scan(&after); err != nil || before != after {
			t.Fatal("migration changed gameplay data", direction, err)
		}
	}
	executeMigration(t, ctx, s, merchantSalesMigration+".up.sql")
	executeMigration(t, ctx, s, startingLoadoutMigration+".up.sql")
	var abilityID int
	if err := s.pool.QueryRow(ctx, `SELECT ability_id FROM character_abilities WHERE character_id=2 LIMIT 1`).Scan(&abilityID); err != nil {
		t.Fatal(err)
	}
	r := db.NewCombatRepository(s.pool)
	result, err := r.Use(ctx, actor, b.ID, combat.UseInput{CharacterID: 2, AbilityID: abilityID, Key: "legacy-win"})
	if err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
	var plans, items int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM battle_loot_rolls),(SELECT count(*) FROM character_items)`).Scan(&plans, &items); err != nil || plans != 0 || items != 0 {
		t.Fatal("retroactive item", plans, items, err)
	}
}

func TestCombatLootDatabaseGuardsHistoryAndDowngrade(t *testing.T) {
	f := lootFixture(t, 10000)
	for _, sql := range []string{
		`UPDATE battle_loot_rolls SET item_template_id=NULL WHERE battle_id=$1`,
		`DELETE FROM battle_loot_rolls WHERE battle_id=$1`,
		`INSERT INTO battle_loot_rolls(battle_id) VALUES($1)`,
	} {
		if _, err := f.s.pool.Exec(f.ctx, sql, f.battle.ID); err == nil {
			t.Fatal("mutable/duplicate roll", sql)
		}
	}
	// Even a direct SQL receipt cannot award an active encounter.
	tx, err := f.s.pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	var itemID int64
	if err = tx.QueryRow(f.ctx, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 2,item_template_id FROM battle_loot_rolls WHERE battle_id=$1 RETURNING id`, f.battle.ID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(f.ctx, `INSERT INTO battle_item_rewards(battle_id,character_id,item_id) VALUES($1,2,$2)`, f.battle.ID, itemID); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(f.ctx); err == nil || !strings.Contains(err.Error(), "battle loot requires") {
		t.Fatal("active encounter received item", err)
	}
	lootCounts(t, f, 0)
	if _, err = f.cast("guarded-win"); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`UPDATE battle_item_rewards SET created_at=clock_timestamp() WHERE battle_id=$1`,
		`DELETE FROM battle_item_rewards WHERE battle_id=$1`,
		`DELETE FROM character_items WHERE id=(SELECT item_id FROM battle_item_rewards WHERE battle_id=$1)`,
	} {
		if _, err = f.s.pool.Exec(f.ctx, sql, f.battle.ID); err == nil {
			t.Fatal("lost reward identity", sql)
		}
	}
	conn, err := f.s.pool.Acquire(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(f.ctx, migrationSQL(t, battleLootMigration+".down.sql"))
	if err == nil || !strings.Contains(err.Error(), "cannot remove battle loot history") {
		t.Fatal("destructive downgrade accepted", err)
	}
	if _, err = conn.Exec(f.ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	lootCounts(t, f, 1)
}
