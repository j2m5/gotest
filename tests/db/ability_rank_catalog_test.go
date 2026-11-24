package db_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gotest/internal/character"
	"gotest/internal/db"
)

const abilityRanksMigration = "20261121000200_ability_ranks"

func TestClassAttackRankForEveryClass(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "class-attack-ranks")
	chars := db.NewCharacterRepository(s.pool)
	skills := db.NewAbilityRepository(s.pool)
	catalog, err := chars.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range catalog.Classes {
		t.Run(class.Code, func(t *testing.T) {
			c, err := chars.Create(ctx, actor, character.CreateInput{
				Name: fmt.Sprintf("Veteran %d", class.ID), FactionID: class.FactionID, ClassID: class.ID,
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := chars.SetActive(ctx, actor, &c.ID); err != nil {
				t.Fatal(err)
			}
			mustExec(t, ctx, s, `UPDATE characters SET level=50, experience=(SELECT experience_required FROM levels WHERE level=50) WHERE id=$1`, c.ID)
			view, err := skills.List(ctx, actor, c.ID)
			if err != nil || len(view.Abilities) != 2 {
				t.Fatalf("loadout: %+v, %v", view, err)
			}
			basic, special := view.Abilities[0], view.Abilities[1]
			if basic.Code != class.Code+"_basic_attack" || basic.Rank != 1 || basic.Damage != 15 || basic.MPCost != 10 ||
				special.Rank != 2 || special.Damage != 34 || special.MPCost != 12 || special.CooldownMS != 6000 {
				t.Fatalf("level 50 loadout: %+v", view.Abilities)
			}
		})
	}
}

func TestAbilityRankMigrationAndReseed(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, abilityRanksMigration)
	actor := repositoryActor(t, ctx, s, 1, "existing-veteran")
	mustExec(t, ctx, s, `UPDATE users SET character_id=1 WHERE id=1;
		UPDATE characters SET level=20, experience=(SELECT experience_required FROM levels WHERE level=20) WHERE id=1;
		INSERT INTO character_abilities(character_id, ability_id, ready_at)
		SELECT 1,id,'2099-01-01' FROM abilities WHERE code='sith_warrior_force_scream'`)
	before := characterStatsSnapshot(t, ctx, s)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, abilityRanksMigration+"."+direction+".sql")
	}
	contents, err := os.ReadFile(filepath.Join("..", "..", "seeds", "37_class_attack_ranks.sql"))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, string(contents))
	mustExec(t, ctx, s, `UPDATE ability_ranks SET damage = 37, required_level = 21
		WHERE ability_id = (SELECT id FROM abilities WHERE code = 'jedi_consular_project') AND rank = 2`)
	mustExec(t, ctx, s, string(contents))
	var total, original, custom int
	err = s.pool.QueryRow(ctx, `SELECT count(*),
		count(*) FILTER (WHERE rank=2 AND required_level=20 AND damage=34 AND mp_cost=12),
		count(*) FILTER (WHERE rank=2 AND required_level=21 AND damage=37 AND mp_cost=12)
		FROM ability_ranks`).Scan(&total, &original, &custom)
	if err != nil || total != 8 || original != 7 || custom != 1 {
		t.Fatalf("total %d, original %d, custom %d, err %v", total, original, custom, err)
	}
	if characterStatsSnapshot(t, ctx, s) != before {
		t.Fatal("migration or seed changed existing player state")
	}
	view, err := db.NewAbilityRepository(s.pool).List(ctx, actor, 1)
	if err != nil || len(view.Abilities) != 1 {
		t.Fatalf("existing veteran's loadout: %+v, %v", view, err)
	}
	special := view.Abilities[0]
	if special.Rank != 2 || special.Damage != 34 || special.MPCost != 12 || special.ReadyAt == nil || special.ReadyAt.Year() != 2099 {
		t.Fatalf("existing veteran's upgrade: %+v", special)
	}
}
