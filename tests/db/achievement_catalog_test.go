package db_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const pveAchievementsMigration = "20261122000200_pve_achievements"
const capitalAchievementSeed = "62_capital_elite_achievement.sql"

func runCapitalAchievementSeed(t *testing.T, s *testStorage) {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join("..", "..", "seeds", capitalAchievementSeed))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(t.Context(), string(contents)); err != nil {
		t.Fatal(err)
	}
}

func TestAchievementCatalogSeedExactTargetsAndPreservesManualEdits(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "61_capital_elite_50.sql")
	// A same-template placement in another location and a nonelite in the same
	// capital must remain unbound. Existing custom bindings must survive reseeds.
	mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
	 SELECT n.location_id,n.npc_template_id,'achievement_control',99,n.level,n.rank
	 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
	 WHERE p.code='coruscant' AND l.code='deep_underlevels' AND n.code='elite';
	 INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
	 SELECT l.id,n.npc_template_id,'achievement_control',99,50,'elite'
	 FROM location_npcs n JOIN locations origin ON origin.id=n.location_id
	 JOIN planets p ON p.id=origin.planet_id JOIN locations l ON l.planet_id=p.id AND l.code='lower_markets'
	 WHERE p.code='coruscant' AND origin.code='deep_underlevels' AND n.code='elite'`)
	mustExec(t, ctx, s, `INSERT INTO achievements(code,name,cartel_coins) VALUES('custom_reward','Custom reward',9);
	 UPDATE location_npcs SET victory_achievement_id=(SELECT id FROM achievements WHERE code='custom_reward')
	 WHERE id=(SELECT n.id FROM location_npcs n JOIN locations l ON l.id=n.location_id
	 JOIN planets p ON p.id=l.planet_id WHERE p.code='dromund_kaas' AND l.code='sealed_sanctum' AND n.code='elite')`)
	runCapitalAchievementSeed(t, s)
	var routes []string
	err := s.pool.QueryRow(ctx, `SELECT array_agg(p.code||'/'||l.code||'/'||n.code||'/'||t.code ORDER BY p.code)
	 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
	 JOIN npc_templates t ON t.id=n.npc_template_id JOIN achievements a ON a.id=n.victory_achievement_id
	 WHERE a.code='capital_elite_victory'`).Scan(&routes)
	if err != nil || !reflect.DeepEqual(routes, []string{"coruscant/deep_underlevels/elite/ancient_automaton"}) {
		t.Fatalf("seed targets: %v, %v", routes, err)
	}
	var name string
	var coins, bindings int
	err = s.pool.QueryRow(ctx, `SELECT name,cartel_coins,(SELECT count(*) FROM location_npcs WHERE victory_achievement_id=a.id)
	 FROM achievements a WHERE code='capital_elite_victory'`).Scan(&name, &coins, &bindings)
	if err != nil || name != "Защитник столицы" || coins != 5 || bindings != 1 {
		t.Fatalf("catalog %q %d %d %v", name, coins, bindings, err)
	}
	mustExec(t, ctx, s, `UPDATE achievements SET name='Manual title',cartel_coins=17 WHERE code='capital_elite_victory';
	 UPDATE location_npcs SET victory_achievement_id=NULL WHERE victory_achievement_id=(SELECT id FROM achievements WHERE code='custom_reward')`)
	runCapitalAchievementSeed(t, s)
	runCapitalAchievementSeed(t, s)
	err = s.pool.QueryRow(ctx, `SELECT name,cartel_coins,(SELECT count(*) FROM location_npcs WHERE victory_achievement_id=a.id)
	 FROM achievements a WHERE code='capital_elite_victory'`).Scan(&name, &coins, &bindings)
	if err != nil || name != "Manual title" || coins != 17 || bindings != 2 {
		t.Fatalf("reseed %q %d %d %v", name, coins, bindings, err)
	}
}

func TestAchievementCatalogRejectsUnsafeWalletMetadata(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	for _, tc := range []struct {
		code, name string
		coins      int
	}{
		{"", "Title", 5}, {"bad code", "Title", 5}, {strings.Repeat("a", 81), "Title", 5},
		{"empty_name", "", 5}, {"space_name", " Title ", 5}, {"newline_name", "Bad\nname", 5},
		{"long_name", strings.Repeat("я", 121), 5}, {"zero", "Title", 0}, {"negative", "Title", -1},
	} {
		if _, err := s.pool.Exec(ctx, `INSERT INTO achievements(code,name,cartel_coins) VALUES($1,$2,$3)`, tc.code, tc.name, tc.coins); err == nil {
			t.Fatalf("accepted invalid metadata %+v", tc)
		}
	}
	mustExec(t, ctx, s, `INSERT INTO achievements(code,name,cartel_coins) VALUES('long_valid',$1,1)`, strings.Repeat("я", 120))
	_, err := s.pool.Exec(ctx, `UPDATE achievements SET code='renamed_reward' WHERE code='long_valid'`)
	requireConstraint(t, err, "23514", "")
}

func TestAchievementMigrationRoundTripPreservesHistoricalContent(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, pveAchievementsMigration)
	before := characterStatsSnapshot(t, ctx, s)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, pveAchievementsMigration+"."+direction+".sql")
		if got := characterStatsSnapshot(t, ctx, s); got != before {
			t.Fatal("migration changed characters")
		}
	}
	var plans, awards int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM battle_achievement_plans),(SELECT count(*) FROM user_achievements)`).Scan(&plans, &awards); err != nil || plans != 0 || awards != 0 {
		t.Fatalf("retroactive achievements: %d %d %v", plans, awards, err)
	}
}

func TestAchievementAwardProvenanceAndSnapshotIntegrity(t *testing.T) {
	f := wonLogFixture(t)
	mustExec(t, f.ctx, f.s, `INSERT INTO achievements(code,name,cartel_coins) VALUES('plan_reward','Planned reward',7),('other_reward','Other reward',3)`)
	mustExec(t, f.ctx, f.s, `INSERT INTO battle_achievement_plans(battle_id,achievement_id,code,name,cartel_coins)
	 SELECT $1,id,code,name,cartel_coins FROM achievements WHERE code='plan_reward'`, f.battle.ID)
	_, err := f.s.pool.Exec(f.ctx, `INSERT INTO user_achievements(user_id,achievement_id,battle_id) SELECT 1,id,$1 FROM achievements WHERE code='other_reward'`, f.battle.ID)
	wantForeignKey(t, err)
	mustExec(t, f.ctx, f.s, `INSERT INTO user_achievements(user_id,achievement_id,battle_id) SELECT 1,id,$1 FROM achievements WHERE code='plan_reward'`, f.battle.ID)
	_, err = f.s.pool.Exec(f.ctx, `INSERT INTO user_achievements(user_id,achievement_id,battle_id) SELECT 1,id,$1 FROM achievements WHERE code='plan_reward'`, f.battle.ID)
	requireConstraint(t, err, "23505", "user_achievements_pkey")
	for _, query := range []string{
		`UPDATE battle_achievement_plans SET cartel_coins=99 WHERE battle_id=$1`,
		`DELETE FROM battle_achievement_plans WHERE battle_id=$1`,
		`UPDATE user_achievements SET user_id=2 WHERE battle_id=$1`,
		`DELETE FROM user_achievements WHERE battle_id=$1`,
	} {
		_, err = f.s.pool.Exec(f.ctx, query, f.battle.ID)
		requireConstraint(t, err, "23514", "")
	}
	mustExec(t, f.ctx, f.s, `UPDATE achievements SET name='Edited catalog',cartel_coins=11 WHERE code='plan_reward'`)
	var name string
	var coins int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT name,cartel_coins FROM battle_achievement_plans WHERE battle_id=$1`, f.battle.ID).Scan(&name, &coins); err != nil || name != "Planned reward" || coins != 7 {
		t.Fatalf("changed snapshot: %q %d %v", name, coins, err)
	}
	conn, err := f.s.pool.Acquire(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(f.ctx, migrationSQL(t, pveAchievementsMigration+".down.sql"))
	if err == nil || !strings.Contains(err.Error(), "cannot remove achievement history") {
		t.Fatalf("unsafe downgrade: %v", err)
	}
	if _, err = conn.Exec(f.ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
}

func TestAchievementAwardRequiresVictoryAndBattleAccount(t *testing.T) {
	for _, wrong := range []string{"active", "other_account"} {
		t.Run(wrong, func(t *testing.T) {
			f := newExecutionFixture(t)
			if wrong == "other_account" {
				mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
				if _, err := f.cast("finish"); err != nil {
					t.Fatal(err)
				}
			}
			mustExec(t, f.ctx, f.s, `INSERT INTO achievements(code,name,cartel_coins) VALUES('requires_victory','Victory reward',5)`)
			mustExec(t, f.ctx, f.s, `INSERT INTO battle_achievement_plans(battle_id,achievement_id,code,name,cartel_coins)
			 SELECT $1,id,code,name,cartel_coins FROM achievements WHERE code='requires_victory'`, f.battle.ID)
			userID := 1
			if wrong == "other_account" {
				userID = 2
			}
			_, err := f.s.pool.Exec(f.ctx, `INSERT INTO user_achievements(user_id,achievement_id,battle_id)
			 SELECT $1,id,$2 FROM achievements WHERE code='requires_victory'`, userID, f.battle.ID)
			requireConstraint(t, err, "23514", "")
		})
	}
}
