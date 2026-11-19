package db_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/item"
	"gotest/internal/maintenance"
)

// A level-one character may defeat a level-ten NPC and receive its item;
// the item level is checked when equipping, not when awarding loot.
func lootFixture(t *testing.T, chance int, prepare ...func(executionFixture)) executionFixture {
	t.Helper()
	s, ctx, actor, other, in := combatFixture(t)
	mustExec(t, ctx, s, `UPDATE location_npcs SET level=10 WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, in.NPCSpawnID)
	mustExec(t, ctx, s, `INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
 SELECT location_npc_id,(SELECT min(id) FROM loot_tables),$2 FROM npc_spawns WHERE id=$1
 ON CONFLICT(location_npc_id) DO UPDATE SET drop_chance_bp=EXCLUDED.drop_chance_bp`, in.NPCSpawnID, chance)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2;
 UPDATE abilities SET damage=10000 WHERE id IN (SELECT ability_id FROM character_abilities WHERE character_id=2)`)
	f := executionFixture{s: s, ctx: ctx, actor: actor, other: other, in: in, r: seededCombatRepository(s.pool, ordinaryCombatSeed)}
	if err := s.pool.QueryRow(ctx, `SELECT ability_id FROM character_abilities WHERE character_id=2 LIMIT 1`).Scan(&f.abilityID); err != nil {
		t.Fatal(err)
	}
	for _, fn := range prepare {
		fn(f)
	}
	result, err := f.r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = result.Battle
	return f
}

func TestCombatLootFiltersBeforePlanningWithoutFallback(t *testing.T) {
	for name, sql := range map[string]string{
		"missing list":         `DELETE FROM npc_loot_tables WHERE location_npc_id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`,
		"foreign class only":   `DELETE FROM loot_table_entries WHERE item_template_id IN (SELECT id FROM item_templates WHERE class_id=(SELECT class_id FROM characters WHERE id=2)) AND $1::integer>0`,
		"NPC below item level": `UPDATE location_npcs SET level=9 WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`,
	} {
		t.Run(name, func(t *testing.T) {
			f := lootFixture(t, 10000, func(f executionFixture) { mustExec(t, f.ctx, f.s, sql, f.in.NPCSpawnID) })
			var planned *int
			if err := f.s.pool.QueryRow(f.ctx, `SELECT item_template_id FROM battle_loot_rolls WHERE battle_id=$1`, f.battle.ID).Scan(&planned); err != nil || planned != nil {
				t.Fatal("ineligible planned loot", planned, err)
			}
			if result, err := f.cast("filtered"); err != nil || result.Battle.Status != combat.Won {
				t.Fatal(result, err)
			}
			lootCounts(t, f, 0)
		})
	}
}

func lootCounts(t *testing.T, f executionFixture, want int) {
	t.Helper()
	var items, receipts int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM character_items),
 (SELECT count(*) FROM battle_item_rewards)`).Scan(&items, &receipts); err != nil || items != want || receipts != want {
		t.Fatalf("items/receipts %d/%d, want %d: %v", items, receipts, want, err)
	}
}

func TestCombatLootVictoryAndConcurrentReplayGrantOnce(t *testing.T) {
	f := lootFixture(t, 10000)
	encoded, err := json.Marshal(f.view(t))
	if err != nil || strings.Contains(string(encoded), `"loot"`) || strings.Contains(string(encoded), "loot_roll") {
		t.Fatal("active view leaked planned loot", err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Go(func() { _, err := f.cast("loot-win"); errs <- err })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	lootCounts(t, f, 1)
	v := f.view(t)
	if v.Battle.Status != combat.Won {
		t.Fatal("expected victory", v.Battle.Status)
	}
	var owner, templateID, classID, playerClass int
	if err = f.s.pool.QueryRow(f.ctx, `SELECT i.character_id,i.item_template_id,t.class_id,c.class_id
 FROM battle_item_rewards r JOIN character_items i ON i.id=r.item_id
 JOIN item_templates t ON t.id=i.item_template_id JOIN characters c ON c.id=i.character_id
 WHERE r.battle_id=$1`, f.battle.ID).Scan(&owner, &templateID, &classID, &playerClass); err != nil || owner != f.in.CharacterID || classID != playerClass {
		t.Fatal("wrong owner/class", owner, classID, playerClass, err)
	}
	// Fresh repository has no cached reward; the durable command returns it unchanged.
	f.r = db.NewCombatRepository(f.s.pool)
	again, err := f.cast("loot-win")
	if err != nil || !again.Replayed || !reflect.DeepEqual(v.Events, f.view(t).Events) {
		t.Fatal("replay changed result", err)
	}
	if _, err = f.cast("another-win"); !errors.Is(err, combat.ErrFinished) {
		t.Fatal(err)
	}
	if _, err = f.r.Retreat(f.ctx, f.actor, f.battle.ID, f.in.CharacterID); err != nil {
		t.Fatal(err)
	}
	lootCounts(t, f, 1)
}

func TestCombatLootChoiceSurvivesCatalogChangesAndFailedVictory(t *testing.T) {
	f := lootFixture(t, 10000)
	var planned int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT item_template_id FROM battle_loot_rolls WHERE battle_id=$1`, f.battle.ID).Scan(&planned); err != nil {
		t.Fatal(err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE npc_loot_tables SET drop_chance_bp=0;
 DELETE FROM loot_table_entries;
 CREATE FUNCTION reject_loot_command() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected loot failure'; END $$;
 CREATE TRIGGER reject_loot_command BEFORE INSERT ON battle_commands FOR EACH ROW EXECUTE FUNCTION reject_loot_command()`)
	before := characterStatsSnapshot(t, f.ctx, f.s)
	if _, err := f.cast("atomic-loot"); err == nil || !strings.Contains(err.Error(), "injected loot failure") {
		t.Fatal("injection failed", err)
	}
	lootCounts(t, f, 0)
	if characterStatsSnapshot(t, f.ctx, f.s) != before || len(f.view(t).Events) != 1 || f.view(t).Battle.Status != combat.Active {
		t.Fatal("partial victory survived rollback")
	}
	var walletEntries, cooldowns int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM wallet_entries WHERE source='pve'),
 (SELECT count(*) FROM character_abilities WHERE character_id=2 AND ready_at>clock_timestamp())`).Scan(&walletEntries, &cooldowns); err != nil || walletEntries != 0 || cooldowns != 0 {
		t.Fatal("partial reward/cooldown", walletEntries, cooldowns, err)
	}
	mustExec(t, f.ctx, f.s, `DROP TRIGGER reject_loot_command ON battle_commands`)
	f.r = db.NewCombatRepository(f.s.pool)
	if result, err := f.cast("atomic-loot"); err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
	lootCounts(t, f, 1)
	var granted int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT item_template_id FROM character_items`).Scan(&granted); err != nil || granted != planned {
		t.Fatal("rerolled loot", planned, granted, err)
	}
}

func TestCombatLootNoDropIsDurable(t *testing.T) {
	for _, chance := range []int{0, 1} {
		t.Run(map[int]string{0: "disabled", 1: "missed roll"}[chance], func(t *testing.T) {
			f := lootFixture(t, chance)
			var planned *int
			if err := f.s.pool.QueryRow(f.ctx, `SELECT item_template_id FROM battle_loot_rolls WHERE battle_id=$1`, f.battle.ID).Scan(&planned); err != nil || planned != nil {
				t.Fatal("expected persisted no drop", planned, err)
			}
			mustExec(t, f.ctx, f.s, `UPDATE npc_loot_tables SET drop_chance_bp=10000`)
			if _, err := f.r.Start(f.ctx, f.actor, f.in); err != nil {
				t.Fatal(err)
			}
			if result, err := f.cast("no-drop"); err != nil || result.Battle.Status != combat.Won {
				t.Fatal(result, err)
			}
			lootCounts(t, f, 0)
		})
	}
}

func TestCombatLootRetreatAndDefeatGiveNoItems(t *testing.T) {
	for _, defeat := range []bool{false, true} {
		t.Run(map[bool]string{false: "retreat", true: "defeat"}[defeat], func(t *testing.T) {
			f := lootFixture(t, 10000)
			want := combat.Retreated
			if defeat {
				want = combat.Defeated
				mustExec(t, f.ctx, f.s, `UPDATE characters SET hp_current=1,hp_regen_remainder=0,hp_updated_at=clock_timestamp() WHERE id=2`)
				f.due(t)
			}
			result, err := f.r.Retreat(f.ctx, f.actor, f.battle.ID, f.in.CharacterID)
			if err != nil || result.Battle.Status != want {
				t.Fatal(result, err)
			}
			lootCounts(t, f, 0)
		})
	}
}

func TestCombatLootSnapshotSurvivesCatalogRenameAndRetention(t *testing.T) {
	f := lootFixture(t, 10000)
	if result, err := f.cast("loot-history"); err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
	won := f.view(t).Events[len(f.view(t).Events)-1]
	// Decode as a public JSON contract: int64 inventory IDs must be strings.
	encoded, _ := json.Marshal(won)
	var event struct {
		Loot *struct {
			ItemID   string        `json:"item_id"`
			Template item.Template `json:"template"`
		} `json:"loot"`
	}
	if err := json.Unmarshal(encoded, &event); err != nil || event.Loot == nil || event.Loot.ItemID == "" || event.Loot.Template.Name == "" {
		t.Fatal("missing typed reward", string(encoded), err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE item_templates SET name='Catalog renamed' WHERE id=$1`, event.Loot.Template.ID)
	old := cloneFinishedLog(t, f, 40)
	if _, err := maintenance.Run(f.ctx, f.s.pool, maintenance.Options{BatchSize: 10, BattleLogs: true}); err != nil {
		t.Fatal(err)
	}
	v := old.view(t)
	if v.LogClearedAt == nil || len(v.Events) != 1 {
		t.Fatal("not archived", v)
	}
	archived, _ := json.Marshal(v.Events[0])
	if !strings.Contains(string(archived), event.Loot.Template.Name) || strings.Contains(string(archived), "Catalog renamed") {
		t.Fatal("reward snapshot changed", string(archived))
	}
	lootCounts(t, f, 1)
}
