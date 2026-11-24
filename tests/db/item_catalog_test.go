package db_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"gotest/internal/seed"
)

const itemCatalogMigration = "20261113000200_item_catalog"

func TestItemCatalogHasDistinctClassAppearancesAndEqualStats(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	rows, err := s.pool.Query(ctx, `SELECT c.code,t.slot,t.name,t.icon,t.required_level,t.quality,
 t.mastery,t.endurance,t.power,t.armor_rating,t.force_tech_power+t.accuracy+t.alacrity+t.critical+t.defense+t.shield+t.absorption,
 t.source_id,t.source_url FROM item_templates t JOIN classes c ON c.id=t.class_id
 WHERE t.code LIKE '%\_starter\_%' ESCAPE '\' ORDER BY c.code,t.slot`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	classes := map[string]map[string]bool{}
	names := map[string]bool{}
	icons := map[[32]byte]string{}
	for rows.Next() {
		var class, slot, name, icon, quality, sourceID, sourceURL string
		var level, mastery, endurance, power, armor, otherStats int
		if err := rows.Scan(&class, &slot, &name, &icon, &level, &quality, &mastery, &endurance, &power, &armor, &otherStats, &sourceID, &sourceURL); err != nil {
			t.Fatal(err)
		}
		if classes[class] == nil {
			classes[class] = map[string]bool{}
		}
		if classes[class][slot] || names[name] {
			t.Fatalf("duplicate class slot or display name: %s/%s %s", class, slot, name)
		}
		classes[class][slot], names[name] = true, true
		want := [4]int{6, 7, 2, 20}
		if slot == "chest" {
			want = [4]int{10, 12, 3, 40}
		}
		if level != 10 || quality != "prototype" || [4]int{mastery, endurance, power, armor} != want || otherStats != 0 {
			t.Fatalf("unexpected starter balance for %s/%s", class, slot)
		}
		if len(sourceID) != 20 || !strings.HasPrefix(sourceURL, "https://swtor.jedipedia.net/en/itm/") {
			t.Fatalf("lost source identity: %s/%s %q %q", class, slot, sourceID, sourceURL)
		}
		if icon != "images/items/"+class+"_starter_"+slot+".png" {
			t.Fatalf("wrong class or slot icon: %s/%s %s", class, slot, icon)
		}
		data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(icon)))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != 56 || img.Bounds().Dy() != 56 {
			t.Fatalf("invalid item PNG: %s %v", icon, err)
		}
		digest := sha256.Sum256(data)
		if previous := icons[digest]; previous != "" {
			t.Fatalf("item appearances share image data: %s and %s", previous, icon)
		}
		icons[digest] = icon
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(classes) != 8 || len(names) != 24 || len(icons) != 24 {
		t.Fatalf("starter coverage: %d classes, %d names, %d icons", len(classes), len(names), len(icons))
	}
	for class, slots := range classes {
		if len(slots) != 3 || !slots["chest"] || !slots["hands"] || !slots["feet"] {
			t.Fatalf("incomplete starter set for %s: %v", class, slots)
		}
	}
}

func TestItemCatalogAndLootIntegrity(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	invalid := []string{
		`UPDATE item_templates SET class_id=2147483647`,
		`UPDATE item_templates SET required_level=51`,
		`UPDATE item_templates SET slot='unknown'`,
		`UPDATE item_templates SET quality='unknown'`,
		`UPDATE item_templates SET icon='../outside.png'`,
		`UPDATE item_templates SET name=' '`,
		`UPDATE item_templates SET source_id=' '`,
		`UPDATE item_templates SET code='invalid code'`,
		`UPDATE loot_table_entries SET weight=0`,
		`UPDATE loot_table_entries SET item_template_id=2147483647`,
		`UPDATE npc_loot_tables SET drop_chance_bp=-1`,
		`UPDATE npc_loot_tables SET drop_chance_bp=10001`,
		`UPDATE npc_loot_tables SET location_npc_id=2147483647`,
		`UPDATE npc_loot_tables SET loot_table_id=2147483647`,
		`INSERT INTO loot_table_entries SELECT * FROM loot_table_entries LIMIT 1`,
	}
	for _, stat := range []string{"mastery", "endurance", "power", "force_tech_power", "accuracy", "alacrity", "critical", "defense", "shield", "absorption", "armor_rating"} {
		invalid = append(invalid, "UPDATE item_templates SET "+stat+"=-1")
	}
	for _, query := range invalid {
		_, err := s.pool.Exec(ctx, query)
		var pgError *pgconn.PgError
		if !errors.As(err, &pgError) || (pgError.Code != "23503" && pgError.Code != "23514" && pgError.Code != "23505") {
			t.Fatalf("invalid data was not rejected by a constraint: %s: %v", query, err)
		}
	}
}

func TestStarterLootCoverageAndReseedPreserveChanges(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	for _, band := range []struct {
		code                                     string
		min, max, entries, normal, strong, elite int
	}{
		{"field_weapons_5", 5, 9, 8, 1000, 2000, 3000},
		{"starter_armor_10", 10, 19, 24, 2000, 3500, 5000},
	} {
		var entries, assigned, expected, invalid int
		err := s.pool.QueryRow(ctx, `WITH target AS (SELECT id FROM loot_tables WHERE code=$1),
 bindings AS (SELECT n.level,n.rank,b.drop_chance_bp FROM npc_loot_tables b
 JOIN target ON target.id=b.loot_table_id JOIN location_npcs n ON n.id=b.location_npc_id)
 SELECT (SELECT count(*) FROM loot_table_entries e JOIN target ON target.id=e.loot_table_id),
 (SELECT count(*) FROM bindings),(SELECT count(*) FROM location_npcs WHERE level BETWEEN $2 AND $3),
 (SELECT count(*) FROM bindings WHERE level NOT BETWEEN $2 AND $3 OR
 drop_chance_bp<>CASE rank WHEN 'normal' THEN $4::int WHEN 'strong' THEN $5::int WHEN 'elite' THEN $6::int END)`,
			band.code, band.min, band.max, band.normal, band.strong, band.elite).Scan(&entries, &assigned, &expected, &invalid)
		if band.code == "starter_armor_10" {
			expected -= 4 // Two capital droids and two strong enemies have their own lists.
		}
		if err != nil || entries != band.entries || assigned == 0 || assigned != expected || invalid != 0 {
			t.Fatalf("%s: entries=%d assigned=%d expected=%d invalid=%d: %v", band.code, entries, assigned, expected, invalid, err)
		}
	}
	mustExec(t, ctx, s, `UPDATE item_templates SET mastery=99,name='Edited starter' WHERE id=(SELECT min(id) FROM item_templates);
 UPDATE item_templates SET weapon_damage=13 WHERE code='trooper_field_weapon';
 UPDATE npc_loot_tables SET drop_chance_bp=1234 WHERE location_npc_id=(SELECT min(location_npc_id) FROM npc_loot_tables);
 UPDATE loot_table_entries SET weight=5 WHERE item_template_id=(SELECT min(item_template_id) FROM loot_table_entries)`)
	const snapshot = `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM item_templates t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM loot_tables t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY loot_table_id,item_template_id) FROM loot_table_entries t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY location_npc_id) FROM npc_loot_tables t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
		t.Fatalf("reseed changed item or loot data: %v", err)
	}
}

func TestItemCatalogMigrationRoundTripPreservesGame(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, itemCatalogMigration)
	const snapshot = `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM characters t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM users t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM location_npcs t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM npc_spawns t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, itemCatalogMigration+"."+direction+".sql")
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || after != before {
			t.Fatalf("%s changed existing game data: %v", direction, err)
		}
	}
}
