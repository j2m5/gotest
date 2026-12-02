package db_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/item"
	"gotest/internal/progression"
)

func TestFieldWeaponClassCatalogAndSources(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	classes, err := db.NewCharacterRepository(s.pool).Catalog(ctx)
	if err != nil || len(classes.Classes) != 8 {
		t.Fatal("class catalog", classes, err)
	}
	catalog := db.NewItemRepository(s.pool)
	icons := map[[32]byte]string{}
	names := map[string]bool{}
	for _, class := range classes.Classes {
		weapons, err := catalog.CatalogForClass(ctx, class.ID, 5)
		if err != nil || len(weapons) != 5 {
			t.Fatalf("%s: expected starter, field, trophy and two crafted weapons, got %d: %v", class.Code, len(weapons), err)
		}
		weapons = slices.DeleteFunc(weapons, func(w item.Template) bool { return strings.HasPrefix(w.Code, "craft_") })
		if len(weapons) != 3 {
			t.Fatalf("%s: expected three original weapon models, got %d", class.Code, len(weapons))
		}
		for _, weapon := range weapons {
			if names[weapon.Name] || weapon.Name == "" || weapon.Icon != "images/items/"+weapon.Code+".png" {
				t.Fatalf("%s: missing or repeated class appearance: %+v", class.Code, weapon)
			}
			names[weapon.Name] = true
			data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(weapon.Icon)))
			if err != nil {
				t.Fatal(err)
			}
			icon, err := png.Decode(bytes.NewReader(data))
			digest := sha256.Sum256(data)
			if err != nil || icon.Bounds().Dx() != 56 || icon.Bounds().Dy() != 56 || icons[digest] != "" {
				t.Fatalf("%s: invalid PNG or identical to %s: %v", weapon.Code, icons[digest], err)
			}
			icons[digest] = weapon.Code
		}
		for i, tier := range []struct {
			suffix, quality                                 string
			damage, power, shopPrice, sellPrice, lootWeight int
		}{
			{"_field_weapon", "premium", 4, 8, 25, 6, 0},
			{"_trophy_weapon", "prototype", 6, 12, 0, 9, 1},
		} {
			w := weapons[i+1] // Catalog orders by required level, then code.
			if w.Code != class.Code+tier.suffix || w.Slot != "main_hand" || w.RequiredLevel != 5 || w.Quality != tier.quality ||
				w.WeaponDamage != tier.damage || w.Stats != (item.Stats{ForceTechPower: tier.power}) ||
				len(w.SourceID) != 20 || !strings.HasPrefix(w.SourceURL, "https://swtor.jedipedia.net/en/itm/") {
				t.Fatalf("%s: incorrect upgrade %+v", class.Code, w)
			}
			var starting bool
			var shop, sell, weight int
			err := s.pool.QueryRow(ctx, `SELECT t.is_starting_weapon,coalesce(o.price_credits,0),coalesce(p.price_credits,0),coalesce(e.weight,0)
 FROM item_templates t CROSS JOIN merchants m CROSS JOIN loot_tables l
 LEFT JOIN merchant_offers o ON o.merchant_id=m.id AND o.item_template_id=t.id AND o.active
 LEFT JOIN merchant_buy_prices p ON p.merchant_id=m.id AND p.item_template_id=t.id AND p.active
 LEFT JOIN loot_table_entries e ON e.loot_table_id=l.id AND e.item_template_id=t.id
 WHERE t.id=$1 AND m.code='equipment' AND l.code='field_weapons_5'`, w.ID).Scan(&starting, &shop, &sell, &weight)
			if err != nil || starting || shop != tier.shopPrice || sell != tier.sellPrice || weight != tier.lootWeight {
				t.Fatalf("%s: starting=%t shop=%d resale=%d loot=%d: %v", w.Code, starting, shop, sell, weight, err)
			}
		}
	}
}

func TestFieldWeaponVictoryAndFirstUpgrade(t *testing.T) {
	s, ctx, actor, _, in := combatFixture(t)
	err := s.pool.QueryRow(ctx, `SELECT sp.id,n.location_id FROM npc_spawns sp JOIN location_npcs n ON n.id=sp.location_npc_id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='coruscant' AND n.level BETWEEN 5 AND 9 AND n.rank='normal' ORDER BY n.level,sp.id LIMIT 1`).Scan(&in.NPCSpawnID, &in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=4,experience=450,location_id=$1 WHERE id=2`, in.LocationID)
	mustExec(t, ctx, s, `SELECT grant_starting_weapon(2);
 INSERT INTO character_abilities(character_id,ability_id)
 SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2 ON CONFLICT DO NOTHING`)
	f := executionFixture{s: s, ctx: ctx, actor: actor, in: in, r: seededCombatRepository(s.pool, [32]byte{15})}
	f.abilityID = basicAbilityID(t, ctx, s, in.CharacterID)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	battle, err := f.r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = battle.Battle
	if win, err := f.cast("first-trophy"); err != nil || win.Battle.Status != combat.Won {
		t.Fatal(win, err)
	}
	events := f.view(t).Events
	reward := events[len(events)-1].Loot
	if reward == nil || reward.Template.Code != "jedi_consular_trophy_weapon" {
		t.Fatalf("expected Consular trophy from a seeded Coruscant NPC: %+v", reward)
	}
	if replay, err := f.cast("first-trophy"); err != nil || !replay.Replayed {
		t.Fatal(replay, err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	view, err := gear.View(ctx, actor, in.CharacterID)
	if err != nil || view.Attributes.WeaponDamage != 2 {
		t.Fatal("starting weapon", view, err)
	}
	change := equipment.Change{CharacterID: in.CharacterID, Slot: "main_hand", ItemID: &reward.ItemID, ExpectedRevision: view.Revision}
	if _, err := gear.Change(ctx, actor, change); !errors.Is(err, equipment.ErrLevelRequired) {
		t.Fatal("level-four equip", err)
	}
	if _, err := db.NewProgressionRepository(s.pool).Grant(ctx, progression.Reward{CharacterID: in.CharacterID, Key: "test:level-five", Experience: 250}); err != nil {
		t.Fatal(err)
	}
	upgraded, err := gear.Change(ctx, actor, change)
	if err != nil || upgraded.Attributes.WeaponDamage != 6 || upgraded.Attributes.Equipment.ForceTechPower != 12 {
		t.Fatal("level-five equip", upgraded, err)
	}
	var owned, trophies int
	err = s.pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER (WHERE id=$1) FROM character_items WHERE character_id=$2 AND sold_at IS NULL`, reward.ItemID, in.CharacterID).Scan(&owned, &trophies)
	if err != nil || owned != 2 || trophies != 1 {
		t.Fatalf("expected the starter and a single trophy, got %d/%d: %v", owned, trophies, err)
	}
}
