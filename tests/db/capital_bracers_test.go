package db_test

import (
	"bytes"
	"crypto/sha256"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/item"
	"gotest/internal/loot"
	"gotest/internal/seed"
)

const capitalBracerList = "capital_strong_wrists_15"

func TestCapitalBracersDropOnlyFromTwoStrongPlacements(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	classes, err := db.NewCharacterRepository(s.pool).Catalog(ctx)
	if err != nil || len(classes.Classes) != 8 {
		t.Fatal("class catalog", classes, err)
	}
	var placements, entries, offers int
	err = s.pool.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM npc_loot_tables b JOIN loot_tables l ON l.id=b.loot_table_id WHERE l.code=$1),
 (SELECT count(*) FROM loot_table_entries e JOIN loot_tables l ON l.id=e.loot_table_id WHERE l.code=$1),
 (SELECT count(*) FROM merchant_offers o JOIN loot_table_entries e ON e.item_template_id=o.item_template_id
 JOIN loot_tables l ON l.id=e.loot_table_id WHERE l.code=$1)`, capitalBracerList).
		Scan(&placements, &entries, &offers)
	if err != nil || placements != 2 || entries != 8 || offers != 0 {
		t.Fatalf("bracer placements, entries, shop offers = %d, %d, %d: %v", placements, entries, offers, err)
	}
	repository := db.NewLootRepository(s.pool)
	for _, target := range []struct{ planet, location, template string }{
		{"coruscant", "workshop_quarter", "gang_enforcer"},
		{"dromund_kaas", "quarry_trails", "imperial_deserter"},
	} {
		var placement int
		err := s.pool.QueryRow(ctx, `SELECT n.id FROM location_npcs n JOIN locations l ON l.id=n.location_id
 JOIN planets p ON p.id=l.planet_id JOIN npc_templates t ON t.id=n.npc_template_id
 WHERE p.code=$1 AND l.code=$2 AND t.code=$3 AND n.code='strong' AND n.rank='strong' AND n.level=18`,
			target.planet, target.location, target.template).Scan(&placement)
		if err != nil {
			t.Fatal(err)
		}
		names, icons := map[string]bool{}, map[[32]byte]bool{}
		for _, class := range classes.Classes {
			table, err := repository.ForNPC(ctx, placement, class.ID)
			if err != nil || table == nil || table.Code != capitalBracerList || table.DropChanceBP != 3500 || len(table.Entries) != 1 {
				t.Fatalf("%s/%s loot: %+v, %v", target.planet, class.Code, table, err)
			}
			wrist := table.Entries[0].Item
			if wrist.Code != class.Code+"_trophy_wrists_15" || wrist.ClassID != class.ID || wrist.Slot != "wrists" || wrist.RequiredLevel != 15 ||
				wrist.Quality != "prototype" || wrist.WeaponDamage != 0 || wrist.Stats != (item.Stats{Endurance: 6, ArmorRating: 12}) {
				t.Fatalf("%s/%s unexpected trophy: %+v", target.planet, class.Code, wrist)
			}
			if wrist.Name == "" || names[wrist.Name] || wrist.Icon != "images/items/"+wrist.Code+".png" ||
				len(wrist.SourceID) != 20 || !strings.HasPrefix(wrist.SourceURL, "https://swtor.jedipedia.net/en/itm/") {
				t.Fatal("invalid class appearance", wrist)
			}
			data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(wrist.Icon)))
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			digest := sha256.Sum256(data)
			if err != nil || img.Bounds().Dx() != 56 || img.Bounds().Dy() != 56 || icons[digest] {
				t.Fatal("invalid or repeated bracer image", wrist.Icon, err)
			}
			names[wrist.Name], icons[digest] = true, true
			drop, err := loot.Select(table, 0.3499, 0.99)
			if err != nil || drop == nil || drop.ID != wrist.ID {
				t.Fatal("last eligible drop roll", drop, err)
			}
			if drop, err := loot.Select(table, 0.35, 0); err != nil || drop != nil {
				t.Fatal("first ineligible drop roll", drop, err)
			}
		}
	}
}

func TestCapitalBracerUpgradePreservesRollsAndCustomLoot(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "34_capital_strong_health.sql")
	actor := repositoryActor(t, ctx, s, 1, "bracer-upgrade")
	in := combat.StartInput{CharacterID: 2, Key: "bracer:before"}
	var placement int
	err := s.pool.QueryRow(ctx, `SELECT n.id,l.id,sp.id FROM location_npcs n JOIN npc_spawns sp ON sp.location_npc_id=n.id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='coruscant' AND l.code='workshop_quarter' AND n.code='strong' AND sp.slot=1`).
		Scan(&placement, &in.LocationID, &in.NPCSpawnID)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	mustExec(t, ctx, s, `UPDATE characters SET level=15,location_id=$1 WHERE id=2`, in.LocationID)
	mustExec(t, ctx, s, `UPDATE npc_loot_tables b SET drop_chance_bp=1234 FROM location_npcs n
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE b.location_npc_id=n.id AND p.code='dromund_kaas' AND l.code='quarry_trails' AND n.code='strong'`)
	mustExec(t, ctx, s, `WITH extra AS (
 INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT location_id,npc_template_id,'other_enforcer',4,level,rank FROM location_npcs WHERE id=$1 RETURNING id)
 INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
 SELECT extra.id,b.loot_table_id,b.drop_chance_bp FROM extra JOIN npc_loot_tables b ON b.location_npc_id=$1`, placement)
	const others = `SELECT jsonb_agg(to_jsonb(b) ORDER BY location_npc_id)::text FROM npc_loot_tables b WHERE location_npc_id<>$1`
	var before, after string
	if err := s.pool.QueryRow(ctx, others, placement).Scan(&before); err != nil {
		t.Fatal(err)
	}
	battles := seededCombatRepository(s.pool, [32]byte{9}) // 19.64% on the shared drop roll.
	original, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	plannedItem := func(battleID int64) string {
		t.Helper()
		var code string
		if err := s.pool.QueryRow(ctx, `SELECT t.code FROM battle_loot_rolls r JOIN item_templates t ON t.id=r.item_template_id WHERE r.battle_id=$1`, battleID).Scan(&code); err != nil {
			t.Fatal(err)
		}
		return code
	}
	oldItem := plannedItem(original.Battle.ID)
	if !strings.HasPrefix(oldItem, "jedi_consular_starter_") {
		t.Fatal("expected original armor", oldItem)
	}
	seeds := testSeedDirectory(t, "", "35_capital_trophy_bracers.sql")
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, seeds); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, others, placement).Scan(&after); err != nil || after != before {
			t.Fatal("changed another or customized binding", err)
		}
	}
	replay, err := battles.Start(ctx, actor, in)
	if err != nil || !replay.Replayed || plannedItem(original.Battle.ID) != oldItem {
		t.Fatal("rerolled an existing fight", replay, err)
	}
	if _, err := battles.Retreat(ctx, actor, original.Battle.ID, in.CharacterID); err != nil {
		t.Fatal(err)
	}
	in.Key = "bracer:after"
	fresh, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	if code := plannedItem(fresh.Battle.ID); code != "jedi_consular_trophy_wrists_15" {
		t.Fatalf("next fight selected %q", code)
	}
}
