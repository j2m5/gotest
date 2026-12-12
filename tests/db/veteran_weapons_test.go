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

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/item"
	"gotest/internal/loot"
	"gotest/internal/merchant"
	"gotest/internal/seed"
)

const veteranLootCode = "capital_veteran_16"

func TestVeteranLootBindingTargetsOnlyAuthoredDroids(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "30_location_npc_health.sql")
	mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT n.location_id,n.npc_template_id,'additional_normal',4,16,'normal'
 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code='coruscant' AND l.code='workshop_quarter' AND n.code='normal';
 UPDATE location_npcs n SET npc_template_id=(SELECT id FROM npc_templates WHERE code='guardian_droid')
 FROM locations l JOIN planets p ON p.id=l.planet_id
 WHERE n.location_id=l.id AND p.code='dromund_kaas' AND l.code='quarry_trails' AND n.code='normal'`)
	if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
		t.Fatal(err)
	}
	var veteran, extraStarter, changedStarter int
	if err := s.pool.QueryRow(ctx, `SELECT
 count(*) FILTER (WHERE t.code='capital_veteran_16'),
 count(*) FILTER (WHERE p.code='coruscant' AND l.code='workshop_quarter' AND n.code='additional_normal' AND t.code='starter_armor_10' AND b.drop_chance_bp=2000),
 count(*) FILTER (WHERE p.code='dromund_kaas' AND l.code='quarry_trails' AND n.code='normal' AND t.code='starter_armor_10' AND b.drop_chance_bp=2000)
 FROM npc_loot_tables b JOIN loot_tables t ON t.id=b.loot_table_id JOIN location_npcs n ON n.id=b.location_npc_id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id`).Scan(&veteran, &extraStarter, &changedStarter); err != nil || veteran != 1 || extraStarter != 1 || changedStarter != 1 {
		t.Fatalf("authored/extra/changed-template bindings: %d/%d/%d %v", veteran, extraStarter, changedStarter, err)
	}
}

func TestVeteranWeaponShopPurchaseAndLevelBoundary(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 150)
	mustExec(t, ctx, s, `UPDATE characters SET level=14 WHERE id=1;
 INSERT INTO character_abilities(character_id,ability_id) SELECT 1,ability_id FROM class_abilities
 WHERE class_id=(SELECT class_id FROM characters WHERE id=1) ON CONFLICT DO NOTHING`)
	shop := merchant.NewService(db.NewMerchantRepository(s.pool))
	catalog, err := shop.Catalog(ctx, actor, 1)
	if err != nil || len(catalog.Offers) != 7 {
		t.Fatal("veteran shop catalog", catalog, err)
	}
	offers := make(map[string]merchant.Offer)
	for i, offer := range catalog.Offers {
		if !strings.HasPrefix(offer.Template.Code, "sith_warrior_") || (i > 0 && catalog.Offers[i-1].Template.RequiredLevel > offer.Template.RequiredLevel) {
			t.Fatal("foreign class or unordered shop offer", offer)
		}
		offers[offer.Template.Code] = offer
	}
	foreign := in
	foreign.ExpectedPrice = 75
	if err := s.pool.QueryRow(ctx, `SELECT o.id FROM merchant_offers o JOIN item_templates t ON t.id=o.item_template_id WHERE t.code='trooper_field_weapon_15'`).Scan(&foreign.OfferID); err != nil {
		t.Fatal(err)
	}
	if _, err := shop.Purchase(ctx, actor, foreign); !errors.Is(err, merchant.ErrOfferUnavailable) {
		t.Fatal("foreign class veteran purchase", err)
	}
	gear := db.NewEquipmentRepository(s.pool)
	view, err := gear.View(ctx, actor, 1)
	if err != nil {
		t.Fatal(err)
	}
	variants := []struct {
		code                          string
		damage, power, speed, special int
		gcd, balanceAfter             int64
	}{
		{"sith_warrior_swift_weapon_15", 7, 14, 480, 5831, 1458, 75},
		{"sith_warrior_field_weapon_15", 8, 16, 0, 6000, 1500, 0},
	}
	itemIDs := make(map[string]int64)
	change := equipment.Change{CharacterID: 1, Slot: "main_hand", ExpectedRevision: view.Revision}
	for _, weapon := range variants {
		offer := offers[weapon.code]
		if offer.Template.RequiredLevel != 15 || offer.PriceCredits != 75 {
			t.Fatal("missing level-fifteen offer", weapon.code, offer)
		}
		in.OfferID, in.ExpectedPrice, in.RequestID = offer.ID, 75, weapon.code
		receipt, err := shop.Purchase(ctx, actor, in)
		if err != nil || receipt.BalanceAfter != weapon.balanceAfter || receipt.PriceCredits != 75 {
			t.Fatal("personal credit purchase", weapon.code, receipt, err)
		}
		if replay, err := shop.Purchase(ctx, actor, in); err != nil || !replay.Replayed || replay.ItemID != receipt.ItemID {
			t.Fatal("duplicate veteran purchase", weapon.code, replay, err)
		}
		itemIDs[weapon.code] = receipt.ItemID
		change.ItemID = &receipt.ItemID
		if _, err := gear.Change(ctx, actor, change); !errors.Is(err, equipment.ErrLevelRequired) {
			t.Fatal("level fourteen equip", weapon.code, err)
		}
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=15 WHERE id=1`)
	for _, weapon := range variants {
		id := itemIDs[weapon.code]
		change.ItemID = &id
		worn, err := gear.Change(ctx, actor, change)
		if err != nil || worn.Attributes.WeaponDamage != weapon.damage || worn.Attributes.Equipment != (item.Stats{ForceTechPower: weapon.power, Alacrity: weapon.speed}) {
			t.Fatal("level fifteen equip", weapon.code, worn, err)
		}
		change.ExpectedRevision = worn.Revision
		bar, err := db.NewAbilityRepository(s.pool).List(ctx, actor, 1)
		if err != nil || len(bar.Abilities) != 2 || bar.GlobalCooldownMS != weapon.gcd || bar.Abilities[1].EffectiveCooldownMS != weapon.special {
			t.Fatal("equipped weapon cooldowns", weapon.code, bar, err)
		}
	}
	var trophyOffers int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM merchant_offers o JOIN item_templates t ON t.id=o.item_template_id WHERE t.required_level=15 AND t.code LIKE '%\_trophy\_weapon\_15' ESCAPE '\'`).Scan(&trophyOffers); err != nil || trophyOffers != 0 {
		t.Fatal("trophy sold by merchant", trophyOffers, err)
	}
}

func TestVeteranWeaponCatalogAndMixedLoot(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	classes, err := db.NewCharacterRepository(s.pool).Catalog(ctx)
	if err != nil || len(classes.Classes) != 8 {
		t.Fatal(classes, err)
	}
	names, icons := map[string]bool{}, map[[32]byte]bool{}
	for _, class := range classes.Classes {
		catalog := db.NewItemRepository(s.pool)
		before, err := catalog.CatalogForClass(ctx, class.ID, 14)
		if err != nil || len(before) != 18 {
			t.Fatalf("%s level fourteen: %d %v", class.Code, len(before), err)
		}
		items, err := catalog.CatalogForClass(ctx, class.ID, 15)
		if err != nil {
			t.Fatal(err)
		}
		weapons := make(map[string]item.Template)
		for _, template := range items {
			if template.RequiredLevel == 15 && template.Slot == "main_hand" {
				weapons[template.Code] = template
			}
		}
		if len(weapons) != 5 {
			t.Fatalf("%s: expected two shop, one trophy and two crafted level-15 weapons, got %d", class.Code, len(weapons))
		}
		for _, tier := range []struct {
			code, quality                       string
			damage, power, speed, price, resale int
		}{{"field", "premium", 8, 16, 0, 75, 18}, {"swift", "premium", 7, 14, 480, 75, 18}, {"trophy", "prototype", 12, 24, 0, 0, 25}} {
			w, found := weapons[class.Code+"_"+tier.code+"_weapon_15"]
			if !found || w.Slot != "main_hand" || w.RequiredLevel != 15 ||
				w.Quality != tier.quality || w.WeaponDamage != tier.damage || w.Stats != (item.Stats{ForceTechPower: tier.power, Alacrity: tier.speed}) ||
				w.Name == "" || names[w.Name] || w.Icon != "images/items/"+w.Code+".png" ||
				len(w.SourceID) != 20 || !strings.HasPrefix(w.SourceURL, "https://swtor.jedipedia.net/en/itm/") {
				t.Fatalf("%s: incorrect veteran weapon %+v", class.Code, w)
			}
			names[w.Name] = true
			data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(w.Icon)))
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			digest := sha256.Sum256(data)
			if err != nil || img.Bounds().Dx() != 56 || img.Bounds().Dy() != 56 || icons[digest] {
				t.Fatalf("%s: invalid or repeated appearance: %v", w.Code, err)
			}
			icons[digest] = true
			var price, resale int
			var starting bool
			err = s.pool.QueryRow(ctx, `SELECT t.is_starting_weapon,coalesce(o.price_credits,0),p.price_credits
 FROM item_templates t JOIN merchants m ON m.code='equipment'
 LEFT JOIN merchant_offers o ON o.merchant_id=m.id AND o.item_template_id=t.id AND o.active
 JOIN merchant_buy_prices p ON p.merchant_id=m.id AND p.item_template_id=t.id AND p.active
 WHERE t.id=$1`, w.ID).Scan(&starting, &price, &resale)
			if err != nil || starting || price != tier.price || resale != tier.resale {
				t.Fatalf("%s prices: %d/%d starting=%t %v", w.Code, price, resale, starting, err)
			}
		}
		for _, target := range []struct{ planet, location string }{{"coruscant", "workshop_quarter"}, {"dromund_kaas", "quarry_trails"}} {
			var placement int
			if err := s.pool.QueryRow(ctx, `SELECT n.id FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code=$1 AND l.code=$2 AND n.level=16 AND n.rank='normal'`, target.planet, target.location).Scan(&placement); err != nil {
				t.Fatal(err)
			}
			table, err := db.NewLootRepository(s.pool).ForNPC(ctx, placement, class.ID)
			if err != nil || table == nil || table.Code != veteranLootCode || table.DropChanceBP != 3000 || len(table.Entries) != 4 {
				t.Fatalf("%s/%s mixed loot: %+v %v", target.planet, class.Code, table, err)
			}
			armor, trophy := 0, 0
			for _, entry := range table.Entries {
				if entry.Item.ClassID != class.ID {
					t.Fatal("foreign class loot", entry)
				}
				if entry.Item.Code == class.Code+"_trophy_weapon_15" && entry.Weight == 3 {
					trophy += entry.Weight
				} else if entry.Item.Code == class.Code+"_starter_"+entry.Item.Slot &&
					(entry.Item.Slot == "chest" || entry.Item.Slot == "hands" || entry.Item.Slot == "feet") &&
					entry.Item.RequiredLevel == 10 && entry.Weight == 2 {
					armor += entry.Weight
				} else {
					t.Fatal("unexpected mixed loot entry", entry)
				}
			}
			if armor != 6 || trophy != 3 {
				t.Fatal("armor/trophy weights", armor, trophy)
			}
			// Exhaust every basis-point roll and item bucket: 20% armor and 10% trophy.
			armorRolls, trophyRolls := 0, 0
			for drop := 0; drop < 10000; drop++ {
				for bucket := 0; bucket < 9; bucket++ {
					chosen, err := loot.Select(table, float64(drop)/10000, float64(bucket)/9)
					if err != nil {
						t.Fatal(err)
					}
					if chosen == nil {
						continue
					}
					if chosen.RequiredLevel == 15 {
						trophyRolls++
					} else {
						armorRolls++
					}
				}
			}
			if armorRolls != 18000 || trophyRolls != 9000 {
				t.Fatalf("absolute armor/trophy odds: %d/%d", armorRolls, trophyRolls)
			}
		}
	}
	var tables, bindings, entries int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM loot_tables WHERE code=$1),
 (SELECT count(*) FROM npc_loot_tables b JOIN loot_tables l ON l.id=b.loot_table_id WHERE l.code=$1),
 (SELECT count(*) FROM loot_table_entries e JOIN loot_tables l ON l.id=e.loot_table_id WHERE l.code=$1)`, veteranLootCode).Scan(&tables, &bindings, &entries); err != nil || tables != 1 || bindings != 2 || entries != 32 {
		t.Fatalf("mixed table scope: %d/%d/%d %v", tables, bindings, entries, err)
	}
}

func TestVeteranWeaponSeedPreservesConfiguredLootAndRepeatedSeeds(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", "30_location_npc_health.sql")
	veteranSeeds := testSeedDirectory(t, "", "33_swift_weapons.sql")
	// Even an edited starter binding is an explicit choice; replace only stock 20%.
	mustExec(t, ctx, s, `UPDATE npc_loot_tables b SET drop_chance_bp=1234 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE b.location_npc_id=n.id AND p.code='coruscant' AND l.code='workshop_quarter' AND n.level=16 AND n.rank='normal'`)
	var before, after string
	const bindings = `SELECT jsonb_agg(to_jsonb(b) ORDER BY b.location_npc_id)::text FROM npc_loot_tables b JOIN location_npcs n ON n.id=b.location_npc_id JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE NOT (p.code='dromund_kaas' AND l.code='quarry_trails' AND n.level=16 AND n.rank='normal')`
	if err := s.pool.QueryRow(ctx, bindings).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Run(ctx, s.pool, veteranSeeds); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, bindings).Scan(&after); err != nil || before != after {
		t.Fatal("changed configured/other loot bindings", err)
	}
	var installed int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM npc_loot_tables b JOIN loot_tables l ON l.id=b.loot_table_id WHERE l.code=$1 AND b.drop_chance_bp=3000`, veteranLootCode).Scan(&installed); err != nil || installed != 1 {
		t.Fatal("stock binding upgrade", installed, err)
	}
	mustExec(t, ctx, s, `UPDATE item_templates SET weapon_damage=91 WHERE code='trooper_field_weapon_15';
 UPDATE item_templates SET alacrity=200 WHERE code='trooper_swift_weapon_15';
 UPDATE npc_loot_tables b SET loot_table_id=(SELECT id FROM loot_tables WHERE code='field_weapons_5'),drop_chance_bp=2000
 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE b.location_npc_id=n.id AND p.code='coruscant' AND l.code='workshop_quarter' AND n.level=16 AND n.rank='normal';
 UPDATE merchant_offers SET active=false,price_credits=123 WHERE item_template_id IN (SELECT id FROM item_templates WHERE code IN ('trooper_field_weapon_15','trooper_swift_weapon_15'));
 UPDATE merchant_buy_prices SET active=false,price_credits=11 WHERE item_template_id IN (SELECT id FROM item_templates WHERE code IN ('trooper_trophy_weapon_15','trooper_swift_weapon_15'));
 UPDATE npc_loot_tables SET drop_chance_bp=2345 WHERE loot_table_id=(SELECT id FROM loot_tables WHERE code='capital_veteran_16');
 UPDATE loot_table_entries SET weight=7 WHERE loot_table_id=(SELECT id FROM loot_tables WHERE code='capital_veteran_16') AND item_template_id=(SELECT id FROM item_templates WHERE code='trooper_trophy_weapon_15')`)
	const snapshot = `SELECT jsonb_build_array((SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM item_templates t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM loot_tables t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY loot_table_id,item_template_id) FROM loot_table_entries t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY location_npc_id) FROM npc_loot_tables t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM merchant_offers t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY merchant_id,item_template_id) FROM merchant_buy_prices t))::text`
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, veteranSeeds); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
			t.Fatal("reseed changed configured veteran content", err)
		}
	}
}

func TestVeteranTrophyVictoryAndLevelFifteenEquip(t *testing.T) {
	for _, planet := range []string{"coruscant", "dromund_kaas"} {
		t.Run(planet, func(t *testing.T) {
			s, ctx, actor, _, in := combatFixture(t)
			classCode := "jedi_consular"
			if planet == "dromund_kaas" {
				classCode = "sith_warrior"
				mustExec(t, ctx, s, `UPDATE characters SET class_id=c.id,faction_id=c.faction_id FROM classes c WHERE characters.id=2 AND c.code=$1`, classCode)
			}
			var placement, classID int
			err := s.pool.QueryRow(ctx, `SELECT sp.id,n.location_id,n.id,(SELECT class_id FROM characters WHERE id=2) FROM npc_spawns sp JOIN location_npcs n ON n.id=sp.location_npc_id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 WHERE p.code=$1 AND l.code IN ('workshop_quarter','quarry_trails') AND n.level=16 AND n.rank='normal'`, planet).Scan(&in.NPCSpawnID, &in.LocationID, &placement, &classID)
			if err != nil {
				t.Fatal(err)
			}
			table, err := db.NewLootRepository(s.pool).ForNPC(ctx, placement, classID)
			if err != nil || table == nil || table.Code != veteranLootCode {
				t.Fatal("missing veteran encounter loot", table, err)
			}
			var combatSeed [32]byte
			found := false
			for i := 0; i < 256; i++ {
				combatSeed[0] = byte(i)
				chosen, err := loot.Select(table, combat.Roll(combatSeed, 0, "loot/drop"), combat.Roll(combatSeed, 0, "loot/item"))
				if err != nil {
					t.Fatal(err)
				}
				if chosen != nil && chosen.Code == classCode+"_trophy_weapon_15" {
					found = true
					break
				}
			}
			if !found {
				t.Fatal("no deterministic trophy seed")
			}
			mustExec(t, ctx, s, `UPDATE characters SET level=14,location_id=$1 WHERE id=2`, in.LocationID)
			mustExec(t, ctx, s, `SELECT grant_starting_weapon(2); INSERT INTO character_abilities(character_id,ability_id)
 SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2 ON CONFLICT DO NOTHING`)
			f := executionFixture{s: s, ctx: ctx, actor: actor, in: in, r: seededCombatRepository(s.pool, combatSeed)}
			f.abilityID = basicAbilityID(t, ctx, s, 2)
			mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
			battle, err := f.r.Start(ctx, actor, in)
			if err != nil {
				t.Fatal(err)
			}
			f.battle = battle.Battle
			if win, err := f.cast("veteran-trophy"); err != nil || win.Battle.Status != combat.Won {
				t.Fatal(win, err)
			}
			events := f.view(t).Events
			reward := events[len(events)-1].Loot
			if reward == nil || reward.Template.Code != classCode+"_trophy_weapon_15" {
				t.Fatal("incorrect trophy", reward)
			}
			if replay, err := f.cast("veteran-trophy"); err != nil || !replay.Replayed {
				t.Fatal(replay, err)
			}
			gear := db.NewEquipmentRepository(s.pool)
			view, err := gear.View(ctx, actor, 2)
			if err != nil {
				t.Fatal(err)
			}
			change := equipment.Change{CharacterID: 2, Slot: "main_hand", ItemID: &reward.ItemID, ExpectedRevision: view.Revision}
			if _, err := gear.Change(ctx, actor, change); !errors.Is(err, equipment.ErrLevelRequired) {
				t.Fatal("level fourteen equip", err)
			}
			mustExec(t, ctx, s, `UPDATE characters SET level=15 WHERE id=2`)
			upgraded, err := gear.Change(ctx, actor, change)
			if err != nil || upgraded.Attributes.WeaponDamage != 12 || upgraded.Attributes.Equipment.ForceTechPower != 24 {
				t.Fatal("level fifteen equip", upgraded, err)
			}
			var items, receipts int
			if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_items WHERE item_template_id=$1),(SELECT count(*) FROM battle_item_rewards WHERE battle_id=$2)`, reward.Template.ID, f.battle.ID).Scan(&items, &receipts); err != nil || items != 1 || receipts != 1 {
				t.Fatal("duplicate trophy", items, receipts, err)
			}
		})
	}
}
