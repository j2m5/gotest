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

	"gotest/internal/character"
	"gotest/internal/db"
	"gotest/internal/inventory"
	"gotest/internal/merchant"
	"gotest/internal/seed"
)

func TestMerchantCatalogContainsWeakerClassSetsAndPreservesEdits(t *testing.T) {
	s, ctx, actor, _ := merchantFixture(t, 0)
	rows, err := s.pool.Query(ctx, `SELECT c.code,v.code,v.name,v.icon,v.slot,v.required_level,v.quality,o.price_credits,
 v.mastery,v.endurance,v.power,v.armor_rating,
 v.weapon_damage+v.force_tech_power+v.accuracy+v.alacrity+v.critical+v.defense+v.shield+v.absorption,
 v.source_id,v.source_url,
 v.mastery<n.mastery AND v.endurance<n.endurance AND v.power<n.power AND v.armor_rating<n.armor_rating,
 EXISTS(SELECT 1 FROM loot_table_entries l WHERE l.item_template_id=v.id)
 FROM merchant_offers o JOIN item_templates v ON v.id=o.item_template_id
 JOIN classes c ON c.id=v.class_id JOIN item_templates n ON n.code=c.code||'_starter_'||v.slot
 WHERE v.slot IN ('chest','hands','feet') AND o.active`)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	fieldClasses := map[string]bool{}
	hashes := map[[32]byte]bool{}
	for rows.Next() {
		var class, code, name, icon, slot, quality, sourceID, sourceURL string
		var level, price, m, e, p, a, other int
		var weaker, loot bool
		if err = rows.Scan(&class, &code, &name, &icon, &slot, &level, &quality, &price, &m, &e, &p, &a, &other, &sourceID, &sourceURL, &weaker, &loot); err != nil {
			t.Fatal(err)
		}
		want := [6]int{10, 20, 5, 6, 1, 16}
		if code == class+"_field_chest" {
			if slot != "chest" || fieldClasses[class] {
				t.Fatalf("unexpected early chest for %s: %s", class, slot)
			}
			fieldClasses[class] = true
			want = [6]int{7, 20, 4, 8, 1, 24}
		} else if slot == "chest" {
			want = [6]int{10, 30, 8, 10, 2, 32}
		}
		if quality != "premium" || !weaker || loot || other != 0 || [6]int{level, price, m, e, p, a} != want {
			t.Fatalf("incorrect merchant item %s", code)
		}
		if name == "" || names[name] || icon != "images/items/"+code+".png" ||
			len(sourceID) != 20 || !strings.HasPrefix(sourceURL, "https://swtor.jedipedia.net/en/itm/") {
			t.Fatalf("invalid class appearance or source for %s", code)
		}
		names[name] = true
		data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(icon)))
		if err != nil {
			t.Fatal(err)
		}
		image, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if image.Bounds().Dx() != 56 || image.Bounds().Dy() != 56 || hashes[sha256.Sum256(data)] {
			t.Fatalf("invalid/repeated icon: %s", icon)
		}
		hashes[sha256.Sum256(data)] = true
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(names) != 32 || len(fieldClasses) != 8 {
		t.Fatalf("merchant armor coverage: %d templates, %d early chests", len(names), len(fieldClasses))
	}
	service := merchant.NewService(db.NewMerchantRepository(s.pool))
	catalog, err := service.Catalog(ctx, actor, 1)
	if err != nil || len(catalog.Offers) != 5 || catalog.CharacterID != 1 {
		t.Fatalf("catalog %+v %v", catalog, err)
	}
	for _, o := range catalog.Offers {
		if !strings.HasPrefix(o.Template.Code, "sith_warrior_") {
			t.Fatal("foreign class offer")
		}
	}
	mustExec(t, ctx, s, `UPDATE merchant_offers SET price_credits=123,active=false WHERE item_template_id=(SELECT id FROM item_templates WHERE code='sith_warrior_field_chest');
 UPDATE merchants SET name='Edited merchant'; UPDATE item_templates SET mastery=77 WHERE code IN ('sith_warrior_vendor_chest','sith_warrior_field_chest')`)
	const snapshot = `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM merchants t),(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM merchant_offers t),(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM item_templates t))::text`
	var before, after string
	if err = s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err = seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
		t.Fatal(err)
	}
	if err = s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
		t.Fatalf("reseed changed edits: %v", err)
	}
	mustExec(t, ctx, s, `UPDATE merchants SET active=false`)
	if _, err = service.Catalog(ctx, actor, 1); !errors.Is(err, merchant.ErrUnavailable) {
		t.Fatalf("inactive merchant: %v", err)
	}
}

func TestMerchantAndInventoryGuardCurrentOwnerSelectionAndSession(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 100)
	shop := merchant.NewService(db.NewMerchantRepository(s.pool))
	bag := inventory.NewService(db.NewInventoryRepository(s.pool))
	for _, state := range []struct {
		sql  string
		want error
	}{
		{`UPDATE users SET character_id=2 WHERE id=1`, character.ErrSelectionChanged},
		{`UPDATE users SET character_id=NULL WHERE id=1`, character.ErrSelectionRequired},
		{`UPDATE users SET character_id=1 WHERE id=1; DELETE FROM sessions WHERE user_id=1`, character.ErrUnauthenticated},
	} {
		mustExec(t, ctx, s, state.sql)
		if _, err := shop.Catalog(ctx, actor, 1); !errors.Is(err, state.want) {
			t.Fatalf("catalog guard: %v", err)
		}
		if _, err := shop.Purchase(ctx, actor, in); !errors.Is(err, state.want) {
			t.Fatalf("purchase guard: %v", err)
		}
		if _, err := bag.List(ctx, actor, 1, 0); !errors.Is(err, state.want) {
			t.Fatalf("inventory guard: %v", err)
		}
	}
	merchantState(t, ctx, s, 100, 0, 0)
}

func TestMerchantMigrationRoundTripPreservesExistingCatalogAndWallets(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, merchantMigration)
	const snapshot = `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM users t),(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM characters t),(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallets t),(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM item_templates t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, merchantMigration+"."+direction+".sql")
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || after != before {
			t.Fatalf("%s affected existing data: %v", direction, err)
		}
	}
}
