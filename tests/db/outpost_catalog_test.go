package db_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"gotest/internal/seed"
)

const outpostMigration = "20261125000200_planet_outposts"

func TestOutpostMigrationRoundTripAndHistoryGuard(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, outpostMigration)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, outpostMigration+"."+direction+".sql")
	}
	installManaanOutposts(t, ctx, s)
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, migrationSQL(t, outpostMigration+".down.sql"))
	if err == nil || !strings.Contains(err.Error(), "cannot remove populated outposts") {
		t.Fatalf("downgrade with history: %v", err)
	}
	if _, err = conn.Exec(context.Background(), "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = conn.QueryRow(ctx, "SELECT count(*) FROM outpost_fronts").Scan(&count); err != nil || count != 5 {
		t.Fatalf("pilot restored: %d %v", count, err)
	}
}

func TestManaanOutpostCatalogAndOccupation(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	count := func(query string) int {
		t.Helper()
		var n int
		if err := s.pool.QueryRow(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count(`SELECT count(*) FROM outposts`) != 0 {
		t.Fatal("ordinary seeds started a pilot")
	}
	issue := func(dir string) {
		t.Helper()
		if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", dir)); err != nil {
			t.Fatal(err)
		}
	}
	issue("manaan-outposts")
	issue("manaan-outposts")
	if count(`SELECT count(*) FROM outposts`) != 5 || count(`SELECT count(*) FROM outpost_garrisons`) != 15 ||
		count(`SELECT count(*) FROM outpost_fronts WHERE owner_faction_id IS NULL AND operation_key IS NULL AND assault_key=''`) != 5 {
		t.Fatal("incorrect pilot count, initial owner or peace state")
	}
	if count(`SELECT count(*) FROM outposts o WHERE difficulty='easy' AND guard_count=2`) != 2 ||
		count(`SELECT count(*) FROM outposts o WHERE difficulty='medium' AND guard_count=3`) != 2 ||
		count(`SELECT count(*) FROM outposts o WHERE difficulty='hard' AND guard_count=5`) != 1 {
		t.Fatal("difficulty distribution")
	}
	if count(`SELECT count(*) FROM outpost_garrisons g JOIN outposts o ON o.id=g.outpost_id JOIN location_npcs n ON n.id=g.location_npc_id WHERE n.location_id=o.location_id AND (SELECT count(*) FROM npc_spawns s WHERE s.location_npc_id=n.id)=o.guard_count`) != 15 {
		t.Fatal("guard count or location")
	}
	if count(`SELECT count(*) FROM outpost_garrisons g JOIN location_npcs n ON n.id=g.location_npc_id
 JOIN npc_loot_tables loot ON loot.location_npc_id=n.id WHERE loot.drop_chance_bp>0
 AND (SELECT count(DISTINCT t.class_id) FROM loot_table_entries e JOIN item_templates t ON t.id=e.item_template_id
      WHERE e.loot_table_id=loot.loot_table_id AND t.required_level<=n.level)=8`) != 15 {
		t.Fatal("all three garrisons at each post must have eligible gear for all eight classes")
	}
	issue("imperial-manaan")
	if count(`SELECT count(*) FROM outpost_fronts WHERE operation_key LIKE 'order:%' AND owner_faction_id IS NULL AND guards_left=guard_count`) != 5 {
		t.Fatal("neutral campaign not opened")
	}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT id FROM factions WHERE code='sith_empire') WHERE code='manaan'`)
	if count(`SELECT count(*) FROM outpost_fronts f JOIN factions a ON a.id=f.owner_faction_id WHERE a.code='sith_empire' AND operation_key IS NULL`) != 5 {
		t.Fatal("all objects should follow captured planet")
	}
	issue("republic-manaan")
	if count(`SELECT count(*) FROM outpost_fronts f JOIN factions a ON a.id=f.owner_faction_id WHERE a.code='sith_empire' AND operation_key LIKE 'invasion:%' AND round_number=1`) != 5 {
		t.Fatal("new invasion used stale fronts")
	}
}
