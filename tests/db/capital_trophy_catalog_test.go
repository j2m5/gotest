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
	"gotest/internal/seed"
)

type capitalTrophy struct {
	list, suffix, slot         string
	republicArea, republicNPC  string
	empireArea, empireNPC      string
	rank                       string
	npcLevel, requiredLevel    int
	chance, damage             int
	experience, credits        int64
	stats                      item.Stats
	beforeSeed, introducedSeed string
}

var weapon20 = capitalTrophy{
	list: "capital_trophy_weapons_20", suffix: "_trophy_weapon_20", slot: "main_hand",
	republicArea: "lower_markets", republicNPC: "contraband_guard", empireArea: "storm_marshes", empireNPC: "swamp_predator",
	rank: "normal", npcLevel: 21, requiredLevel: 20,
	chance: 1000, damage: 18, stats: item.Stats{ForceTechPower: 36}, experience: 270, credits: 63,
	beforeSeed: "37_class_attack_ranks.sql", introducedSeed: "38_capital_trophy_weapons.sql",
}

var belt20 = capitalTrophy{
	list: "capital_strong_belts_20", suffix: "_trophy_belt_20", slot: "waist",
	republicArea: "lower_markets", republicNPC: "hired_sharpshooter", empireArea: "storm_marshes", empireNPC: "jungle_predator",
	rank: "strong", npcLevel: 23, requiredLevel: 20,
	chance: 3500, stats: item.Stats{Endurance: 5, ArmorRating: 8}, experience: 230, credits: 138,
	beforeSeed: "39_capital_strong_23_health.sql", introducedSeed: "40_capital_trophy_belts.sql",
}

var legs25 = capitalTrophy{
	list: "capital_trophy_legs_25", suffix: "_trophy_legs_25", slot: "legs",
	republicArea: "abandoned_factories", republicNPC: "rogue_loader", empireArea: "forgotten_ruins", empireNPC: "tomb_raider",
	rank: "normal", npcLevel: 26, requiredLevel: 25,
	chance: 1000, stats: item.Stats{Endurance: 5, ArmorRating: 10}, experience: 430, credits: 78,
	beforeSeed: "41_capital_normal_26_experience.sql", introducedSeed: "42_capital_trophy_leggings.sql",
}

var helmet25 = capitalTrophy{
	list: "capital_strong_helmets_25", suffix: "_trophy_helmet_25", slot: "head",
	republicArea: "abandoned_factories", republicNPC: "rogue_sentry", empireArea: "forgotten_ruins", empireNPC: "guardian_droid",
	rank: "strong", npcLevel: 28, requiredLevel: 25,
	chance: 3500, stats: item.Stats{Mastery: 4, Endurance: 3, ArmorRating: 6}, experience: 280, credits: 168,
	beforeSeed: "43_capital_strong_28_health.sql", introducedSeed: "44_capital_trophy_helmets.sql",
}

var weapon30 = capitalTrophy{
	list: "capital_trophy_weapons_30", suffix: "_trophy_weapon_30", slot: "main_hand",
	republicArea: "transit_tunnels", republicNPC: "tunnel_beast", empireArea: "shadow_gorges", empireNPC: "cave_predator",
	rank: "normal", npcLevel: 31, requiredLevel: 30,
	chance: 1000, damage: 21, stats: item.Stats{ForceTechPower: 42}, experience: 770, credits: 93,
	beforeSeed: "45_capital_normal_31_experience.sql", introducedSeed: "46_capital_trophy_weapons_30.sql",
}

var gloves30 = capitalTrophy{
	list: "capital_strong_gloves_30", suffix: "_trophy_gloves_30", slot: "hands",
	republicArea: "transit_tunnels", republicNPC: "hired_sharpshooter", empireArea: "shadow_gorges", empireNPC: "imperial_deserter",
	rank: "strong", npcLevel: 33, requiredLevel: 30,
	chance: 3500, stats: item.Stats{Mastery: 8, Endurance: 9, Power: 3, ArmorRating: 24}, experience: 330, credits: 198,
	beforeSeed: "47_capital_strong_33_health.sql", introducedSeed: "48_capital_trophy_gloves_30.sql",
}

var boots35 = capitalTrophy{
	list: "capital_trophy_boots_35", suffix: "_trophy_boots_35", slot: "feet",
	republicArea: "power_sublevels", republicNPC: "rogue_sentry", empireArea: "ancient_catacombs", empireNPC: "tomb_raider",
	rank: "normal", npcLevel: 36, requiredLevel: 35,
	chance: 1000, stats: item.Stats{Mastery: 8, Endurance: 10, Power: 3, ArmorRating: 26}, experience: 1200, credits: 108,
	beforeSeed: "49_capital_normal_36_experience.sql", introducedSeed: "50_capital_trophy_boots_35.sql",
}

var chest35 = capitalTrophy{
	list: "capital_strong_chests_35", suffix: "_trophy_chest_35", slot: "chest",
	republicArea: "power_sublevels", republicNPC: "gang_enforcer", empireArea: "ancient_catacombs", empireNPC: "guardian_droid",
	rank: "strong", npcLevel: 38, requiredLevel: 35,
	chance: 3500, stats: item.Stats{Mastery: 13, Endurance: 15, Power: 4, ArmorRating: 46}, experience: 380, credits: 228,
	beforeSeed: "51_capital_strong_38_health.sql", introducedSeed: "52_capital_trophy_chests_35.sql",
}

var wrists40 = capitalTrophy{
	list: "capital_trophy_wrists_40", suffix: "_trophy_wrists_40", slot: "wrists",
	republicArea: "sealed_sectors", republicNPC: "tunnel_beast", empireArea: "ritual_grounds", empireNPC: "secret_cultist",
	rank: "normal", npcLevel: 41, requiredLevel: 40,
	chance: 1000, stats: item.Stats{Endurance: 10, ArmorRating: 20}, experience: 2200, credits: 123,
	beforeSeed: "53_capital_normal_41_experience.sql", introducedSeed: "54_capital_trophy_bracers_40.sql",
}

var belt40 = capitalTrophy{
	list: "capital_strong_belts_40", suffix: "_trophy_belt_40", slot: "waist",
	republicArea: "sealed_sectors", republicNPC: "rogue_sentry", empireArea: "ritual_grounds", empireNPC: "guardian_droid",
	rank: "strong", npcLevel: 43, requiredLevel: 40,
	chance: 3500, stats: item.Stats{Endurance: 10, ArmorRating: 20}, experience: 430, credits: 258,
	beforeSeed: "55_capital_strong_43_health.sql", introducedSeed: "56_capital_trophy_belts_40.sql",
}

var legs45 = capitalTrophy{
	list: "capital_trophy_legs_45", suffix: "_trophy_legs_45", slot: "legs",
	republicArea: "deep_underlevels", republicNPC: "tunnel_beast", empireArea: "sealed_sanctum", empireNPC: "guardian_droid",
	rank: "normal", npcLevel: 46, requiredLevel: 45,
	chance: 1500, stats: item.Stats{Endurance: 12, ArmorRating: 24}, experience: 4500, credits: 138,
	beforeSeed: "57_capital_normal_46_experience.sql", introducedSeed: "58_capital_trophy_leggings_45.sql",
}

var helmet45 = capitalTrophy{
	list: "capital_strong_helmets_45", suffix: "_trophy_helmet_45", slot: "head",
	republicArea: "deep_underlevels", republicNPC: "gang_leader", empireArea: "sealed_sanctum", empireNPC: "secret_cultist",
	rank: "strong", npcLevel: 48, requiredLevel: 45,
	chance: 3500, stats: item.Stats{Mastery: 7, Endurance: 5, ArmorRating: 10}, experience: 480, credits: 288,
	beforeSeed: "59_capital_strong_48_health.sql", introducedSeed: "60_capital_trophy_helmets_45.sql",
}

func TestCapitalHelmet45ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, helmet45)
}

func TestCapitalHelmet45UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, helmet45)
}

func TestCapitalLegs45ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, legs45)
	s, ctx := characterTestStorage(t, true)
	var models, prices, wrongLevel int
	err := s.pool.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM item_templates t JOIN classes c ON c.id=t.class_id WHERE t.code=c.code||'_trophy_legs_45'),
 (SELECT count(*) FROM merchant_buy_prices b JOIN merchants m ON m.id=b.merchant_id
  JOIN item_templates t ON t.id=b.item_template_id JOIN classes c ON c.id=t.class_id
  WHERE t.code=c.code||'_trophy_legs_45' AND m.code='equipment' AND b.active AND b.price_credits=65),
 (SELECT count(*) FROM npc_loot_tables b JOIN loot_tables lt ON lt.id=b.loot_table_id
  JOIN location_npcs n ON n.id=b.location_npc_id JOIN npc_templates nt ON nt.id=n.npc_template_id
  WHERE lt.code='capital_trophy_legs_45' AND nt.code IN ('tunnel_beast','guardian_droid') AND n.level=41)`).Scan(&models, &prices, &wrongLevel)
	if err != nil || models != 8 || prices != 8 || wrongLevel != 0 {
		t.Fatalf("level-45 legs=%d resale prices=%d level41 bindings=%d: %v", models, prices, wrongLevel, err)
	}
	mustExec(t, ctx, s, `UPDATE item_templates SET endurance=77,name='Edited legs'
 WHERE code='jedi_consular_trophy_legs_45';
 UPDATE loot_table_entries SET weight=3 WHERE item_template_id=(SELECT id FROM item_templates WHERE code='jedi_consular_trophy_legs_45')`)
	const snapshot = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM item_templates t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY loot_table_id,item_template_id) FROM loot_table_entries t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY location_npc_id) FROM npc_loot_tables t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
			t.Fatal(err)
		}
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
			t.Fatal("reseed changed edited trophy or loot", err)
		}
	}
}

func TestCapitalLegs45UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, legs45)
}

func TestCapitalWeapon20ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, weapon20)
}

func TestCapitalBelt20ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, belt20)
}

func TestCapitalLegs25ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, legs25)
}

func TestCapitalHelmet25ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, helmet25)
}

func TestCapitalWeapon30ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, weapon30)
}

func TestCapitalGloves30ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, gloves30)
}

func TestCapitalBoots35ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, boots35)
}

func TestCapitalChest35ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, chest35)
}

func TestCapitalWrists40ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, wrists40)
}

func TestCapitalBelt40ClassCatalog(t *testing.T) {
	checkCapitalTrophyCatalog(t, belt40)
}

func checkCapitalTrophyCatalog(t *testing.T, reward capitalTrophy) {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	var bindings, republic, empire, entries, offers int
	err := s.pool.QueryRow(ctx, `SELECT count(*),
 COALESCE(min(n.id) FILTER (WHERE (p.code,l.code,t.code)=('coruscant',$2,$3) AND n.code=$6 AND n.rank=$6 AND n.level=$7),0),
 COALESCE(min(n.id) FILTER (WHERE (p.code,l.code,t.code)=('dromund_kaas',$4,$5) AND n.code=$6 AND n.rank=$6 AND n.level=$7),0),
 (SELECT count(*) FROM loot_table_entries e JOIN loot_tables lt ON lt.id=e.loot_table_id WHERE lt.code=$1),
 (SELECT count(*) FROM merchant_offers o JOIN item_templates t ON t.id=o.item_template_id
  JOIN classes c ON c.id=t.class_id WHERE t.code=c.code||$8)
 FROM npc_loot_tables b JOIN loot_tables lt ON lt.id=b.loot_table_id
 JOIN location_npcs n ON n.id=b.location_npc_id JOIN locations l ON l.id=n.location_id
 JOIN planets p ON p.id=l.planet_id JOIN npc_templates t ON t.id=n.npc_template_id WHERE lt.code=$1`,
		reward.list, reward.republicArea, reward.republicNPC, reward.empireArea, reward.empireNPC, reward.rank, reward.npcLevel, reward.suffix).
		Scan(&bindings, &republic, &empire, &entries, &offers)
	if err != nil || bindings != 2 || republic == 0 || empire == 0 || entries != 8 || offers != 0 {
		t.Fatalf("%s: bindings=%d republic=%d empire=%d entries=%d offers=%d: %v", reward.list, bindings, republic, empire, entries, offers, err)
	}

	classes, err := db.NewCharacterRepository(s.pool).Catalog(ctx)
	if err != nil || len(classes.Classes) != 8 {
		t.Fatal("class catalog", classes, err)
	}
	loot := db.NewLootRepository(s.pool)
	names, sources, icons := map[string]bool{}, map[string]bool{}, map[[32]byte]bool{}
	for _, class := range classes.Classes {
		var model item.Template
		for _, placement := range []int{republic, empire} {
			table, err := loot.ForNPC(ctx, placement, class.ID)
			if err != nil || table == nil || table.Code != reward.list || table.DropChanceBP != reward.chance ||
				len(table.Entries) != 1 || table.Entries[0].Weight != 1 {
				t.Fatalf("%s/%d loot: %+v, %v", class.Code, placement, table, err)
			}
			model = table.Entries[0].Item
			if model.Code != class.Code+reward.suffix || model.ClassID != class.ID || model.RequiredLevel != reward.requiredLevel ||
				model.Slot != reward.slot || model.Quality != "prototype" || model.WeaponDamage != reward.damage || model.Stats != reward.stats {
				t.Fatalf("%s/%d trophy: %+v", class.Code, placement, model)
			}
		}
		if model.Name == "" || names[model.Name] || len(model.SourceID) != 20 || sources[model.SourceID] ||
			!strings.HasPrefix(model.SourceURL, "https://swtor.jedipedia.net/en/itm/") || model.Icon != "images/items/"+model.Code+".png" {
			t.Fatalf("%s class appearance: %+v", class.Code, model)
		}
		data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", filepath.FromSlash(model.Icon)))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		hash := sha256.Sum256(data)
		if err != nil || img.Bounds().Dx() != 56 || img.Bounds().Dy() != 56 || icons[hash] {
			t.Fatalf("%s icon is invalid or duplicated: %v", model.Code, err)
		}
		names[model.Name], sources[model.SourceID], icons[hash] = true, true, true
	}
}

func TestCapitalWeapon20UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, weapon20)
}

func TestCapitalBelt20UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, belt20)
}

func TestCapitalLegs25UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, legs25)
}

func TestCapitalHelmet25UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, helmet25)
}

func TestCapitalWeapon30UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, weapon30)
}

func TestCapitalGloves30UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, gloves30)
}

func TestCapitalBoots35UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, boots35)
}

func TestCapitalChest35UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, chest35)
}

func TestCapitalWrists40UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, wrists40)
}

func TestCapitalBelt40UpgradeKeepsExistingRollAndCustomBinding(t *testing.T) {
	checkCapitalTrophyUpgrade(t, belt40)
}

func checkCapitalTrophyUpgrade(t *testing.T, reward capitalTrophy) {
	t.Helper()
	s, ctx := characterTestStorageThroughSeed(t, "", reward.beforeSeed)
	actor := repositoryActor(t, ctx, s, 1, "capital-trophy-upgrade")
	in := combat.StartInput{CharacterID: 2, Key: "trophy:old"}
	err := s.pool.QueryRow(ctx, `SELECT l.id,sp.id FROM locations l JOIN planets p ON p.id=l.planet_id
 JOIN location_npcs n ON n.location_id=l.id JOIN npc_spawns sp ON sp.location_npc_id=n.id
 WHERE p.code='coruscant' AND l.code=$1 AND n.code=$2 AND sp.slot=1`, reward.republicArea, reward.rank).Scan(&in.LocationID, &in.NPCSpawnID)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=2`, in.LocationID)
	mustExec(t, ctx, s, `INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
 SELECT n.id,lt.id,1234 FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN loot_tables lt ON lt.code='starter_armor_10' WHERE p.code='dromund_kaas' AND l.code=$1 AND n.code=$2`, reward.empireArea, reward.rank)

	battles := seededCombatRepository(s.pool, [32]byte{15}) // Drop roll is below 1%.
	old, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	catalog := testSeedDirectory(t, "", reward.introducedSeed)
	for range 2 {
		if _, err := seed.Run(ctx, s.pool, catalog); err != nil {
			t.Fatal(err)
		}
	}
	var oldLootEmpty, customUnchanged bool
	err = s.pool.QueryRow(ctx, `SELECT r.item_template_id IS NULL, EXISTS (
 SELECT FROM npc_loot_tables b JOIN loot_tables lt ON lt.id=b.loot_table_id JOIN location_npcs n ON n.id=b.location_npc_id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id WHERE p.code='dromund_kaas' AND l.code=$2
 AND n.code=$3 AND lt.code='starter_armor_10' AND b.drop_chance_bp=1234) FROM battle_loot_rolls r WHERE r.battle_id=$1`, old.Battle.ID, reward.empireArea, reward.rank).
		Scan(&oldLootEmpty, &customUnchanged)
	if err != nil || !oldLootEmpty || !customUnchanged {
		t.Fatalf("old no-drop=%v, custom binding preserved=%v, %v", oldLootEmpty, customUnchanged, err)
	}
	if _, err := battles.Retreat(ctx, actor, old.Battle.ID, in.CharacterID); err != nil {
		t.Fatal(err)
	}
	in.Key = "trophy:new"
	fresh, err := battles.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	var code string
	err = s.pool.QueryRow(ctx, `SELECT t.code FROM battle_loot_rolls r JOIN item_templates t ON t.id=r.item_template_id
 WHERE r.battle_id=$1`, fresh.Battle.ID).Scan(&code)
	if err != nil || code != "jedi_consular"+reward.suffix {
		t.Fatalf("post-upgrade roll = %q, %v", code, err)
	}
}
