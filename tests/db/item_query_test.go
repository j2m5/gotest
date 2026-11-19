package db_test

import (
	"testing"

	"gotest/internal/db"
	"gotest/internal/item"
)

func TestItemCatalogFiltersClassAndRequiredLevel(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	repository := db.NewItemRepository(s.pool)
	rows, err := s.pool.Query(ctx, `SELECT id FROM classes ORDER BY code`)
	if err != nil {
		t.Fatal(err)
	}
	var classIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		classIDs = append(classIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, classID := range append(classIDs, 2147483647) {
		for _, level := range []int{9, 10, 50} {
			items, err := repository.CatalogForClass(ctx, classID, level)
			want := 6
			if level < 10 || classID == 2147483647 {
				want = 0
			}
			if err != nil || items == nil || len(items) != want {
				t.Fatalf("class %d level %d: %+v %v", classID, level, items, err)
			}
			for i, template := range items {
				if template.ClassID != classID || template.RequiredLevel > level || (i > 0 && items[i-1].Code >= template.Code) {
					t.Fatalf("wrong class/level or unstable ordering: %+v", items)
				}
			}
		}
	}
}

func TestItemCatalogReadsNumericStatsAndExternalIdentityExactly(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	mustExec(t, ctx, s, `UPDATE item_templates SET mastery=1,endurance=2,power=3,force_tech_power=4,
 accuracy=5,alacrity=6,critical=7,defense=8,shield=9,absorption=10,armor_rating=11,
 description='Individual balance',source_id='18446744073709551615'
 WHERE code='sith_warrior_starter_chest'`)
	var classID int
	if err := s.pool.QueryRow(ctx, `SELECT id FROM classes WHERE code='sith_warrior'`).Scan(&classID); err != nil {
		t.Fatal(err)
	}
	const snapshot = `SELECT jsonb_agg(to_jsonb(t) ORDER BY id)::text FROM item_templates t`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	items, err := db.NewItemRepository(s.pool).CatalogForClass(ctx, classID, 10)
	if err != nil || len(items) != 6 {
		t.Fatalf("read items: %+v %v", items, err)
	}
	want := item.Stats{Mastery: 1, Endurance: 2, Power: 3, ForceTechPower: 4, Accuracy: 5, Alacrity: 6, Critical: 7, Defense: 8, Shield: 9, Absorption: 10, ArmorRating: 11}
	if items[0].Stats != want || items[0].SourceID != "18446744073709551615" || items[0].Description != "Individual balance" {
		t.Fatalf("lost numeric stats or source data: %+v", items[0])
	}
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
		t.Fatalf("catalog read changed state: %v", err)
	}
}

func TestNPCLootListFiltersBeforeChoosingClassVariants(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	repository := db.NewLootRepository(s.pool)
	for _, rank := range []struct {
		name   string
		chance int
	}{{"normal", 2000}, {"strong", 3500}, {"elite", 5000}} {
		var locationNPCID int
		if err := s.pool.QueryRow(ctx, `SELECT min(n.id) FROM location_npcs n JOIN npc_loot_tables b ON b.location_npc_id=n.id WHERE n.rank=$1`, rank.name).Scan(&locationNPCID); err != nil {
			t.Fatal(err)
		}
		for _, class := range []string{"sith_warrior", "sith_inquisitor", "imperial_agent", "bounty_hunter", "jedi_knight", "jedi_consular", "smuggler", "trooper"} {
			var classID int
			if err := s.pool.QueryRow(ctx, `SELECT id FROM classes WHERE code=$1`, class).Scan(&classID); err != nil {
				t.Fatal(err)
			}
			table, err := repository.ForNPC(ctx, locationNPCID, classID)
			if err != nil || table == nil || len(table.Entries) != 3 || table.DropChanceBP != rank.chance || table.LocationNPCID != locationNPCID {
				t.Fatalf("loot for %s/%s: %+v %v", class, rank.name, table, err)
			}
			for _, entry := range table.Entries {
				if entry.Item.ClassID != classID || entry.Weight != 1 || entry.Item.RequiredLevel != 10 {
					t.Fatalf("wrong class or weight in loot for %s: %+v", class, entry)
				}
			}
		}
	}
}

func TestNPCLootListDoesNotFallBackToOtherClassesOrHighLevelItems(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	repository := db.NewLootRepository(s.pool)
	var locationNPCID, classID, otherClassID int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT min(location_npc_id) FROM npc_loot_tables),
 (SELECT id FROM classes WHERE code='sith_warrior'),(SELECT id FROM classes WHERE code='bounty_hunter')`).Scan(&locationNPCID, &classID, &otherClassID); err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][2]int{{-1, classID}, {locationNPCID, -1}} {
		if table, err := repository.ForNPC(ctx, ids[0], ids[1]); err != nil || table != nil {
			t.Fatalf("missing placement/class returned loot: %+v %v", table, err)
		}
	}
	mustExec(t, ctx, s, `DELETE FROM loot_table_entries WHERE item_template_id IN (SELECT id FROM item_templates WHERE class_id=$1)`, classID)
	if table, err := repository.ForNPC(ctx, locationNPCID, classID); err != nil || table != nil {
		t.Fatalf("missing class fell back to another class: %+v %v", table, err)
	}
	if table, err := repository.ForNPC(ctx, locationNPCID, otherClassID); err != nil || table == nil || len(table.Entries) != 3 {
		t.Fatalf("removing one class changed another class: %+v %v", table, err)
	}
	mustExec(t, ctx, s, `UPDATE location_npcs SET level=9 WHERE id=$1`, locationNPCID)
	if table, err := repository.ForNPC(ctx, locationNPCID, otherClassID); err != nil || table != nil {
		t.Fatalf("low-level NPC exposes higher-level loot: %+v %v", table, err)
	}
}
