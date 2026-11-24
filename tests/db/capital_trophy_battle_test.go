package db_test

import (
	"errors"
	"reflect"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/item"
	"gotest/internal/progression"
)

func TestCapitalWeapon20VictoryReplayAndEquipment(t *testing.T) {
	checkCapitalTrophyVictory(t, weapon20, 18, item.Stats{ForceTechPower: 36})
}

func TestCapitalBelt20VictoryReplayAndEquipment(t *testing.T) {
	// The belt fills the waist slot alongside the starting weapon.
	checkCapitalTrophyVictory(t, belt20, 2, item.Stats{ForceTechPower: 4, Endurance: 5, ArmorRating: 8})
}

func TestCapitalLegs25VictoryReplayAndEquipment(t *testing.T) {
	checkCapitalTrophyVictory(t, legs25, 2, item.Stats{ForceTechPower: 4, Endurance: 5, ArmorRating: 10})
}

func TestCapitalHelmet25VictoryReplayAndEquipment(t *testing.T) {
	checkCapitalTrophyVictory(t, helmet25, 2, item.Stats{ForceTechPower: 4, Mastery: 4, Endurance: 3, ArmorRating: 6})
}

func TestCapitalWeapon30VictoryReplayAndEquipment(t *testing.T) {
	checkCapitalTrophyVictory(t, weapon30, 21, item.Stats{ForceTechPower: 42})
}

func TestCapitalGloves30VictoryReplayAndEquipment(t *testing.T) {
	worn := gloves30.stats
	worn.ForceTechPower += 4 // The fixture also wears its starting weapon.
	checkCapitalTrophyVictory(t, gloves30, 2, worn)
}

func TestCapitalBoots35VictoryReplayAndEquipment(t *testing.T) {
	worn := boots35.stats
	worn.ForceTechPower += 4 // The fixture also wears its starting weapon.
	checkCapitalTrophyVictory(t, boots35, 2, worn)
}

func TestCapitalChest35VictoryReplayAndEquipment(t *testing.T) {
	worn := chest35.stats
	worn.ForceTechPower += 4 // The fixture also wears its starting weapon.
	checkCapitalTrophyVictory(t, chest35, 2, worn)
}

func TestCapitalWrists40VictoryReplayAndEquipment(t *testing.T) {
	worn := wrists40.stats
	worn.ForceTechPower += 4 // The fixture also wears its starting weapon.
	checkCapitalTrophyVictory(t, wrists40, 2, worn)
}

func TestCapitalBelt40VictoryReplayAndEquipment(t *testing.T) {
	worn := belt40.stats
	worn.ForceTechPower += 4 // The fixture also wears its starting weapon.
	checkCapitalTrophyVictory(t, belt40, 2, worn)
}

func TestCapitalLegs45VictoryReplayAndEquipment(t *testing.T) {
	worn := legs45.stats
	worn.ForceTechPower += 4
	checkCapitalTrophyVictory(t, legs45, 2, worn)
}

func TestCapitalHelmet45VictoryReplayAndEquipment(t *testing.T) {
	worn := helmet45.stats
	worn.ForceTechPower += 4
	checkCapitalTrophyVictory(t, helmet45, 2, worn)
}

func checkCapitalTrophyVictory(t *testing.T, reward capitalTrophy, equippedDamage int, equippedStats item.Stats) {
	t.Helper()
	priorLevel := reward.requiredLevel - 1
	for _, target := range []struct{ planet, location, npc, class string }{
		{"coruscant", reward.republicArea, reward.republicNPC, "jedi_consular"},
		{"dromund_kaas", reward.empireArea, reward.empireNPC, "sith_warrior"},
	} {
		for _, roll := range []struct {
			name string
			seed byte
			drop bool
		}{{"drop", 39, true}, {"no_drop", 0, false}} { // Loot rolls of 2.89% and 42.11%, both with ordinary hits.
			t.Run(target.planet+"/"+roll.name, func(t *testing.T) {
				s, ctx, actor, _, in := combatFixture(t)
				var placement, classID int
				if err := s.pool.QueryRow(ctx, `SELECT sp.id,n.location_id,n.id,c.id
 FROM npc_spawns sp JOIN location_npcs n ON n.id=sp.location_npc_id
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN npc_templates nt ON nt.id=n.npc_template_id CROSS JOIN classes c
 WHERE p.code=$1 AND l.code=$2 AND nt.code=$3 AND n.code=$5
 AND n.rank=$5 AND n.level=$6 AND sp.slot=1 AND c.code=$4`,
					target.planet, target.location, target.npc, target.class, reward.rank, reward.npcLevel).Scan(&in.NPCSpawnID, &in.LocationID, &placement, &classID); err != nil {
					t.Fatal(err)
				}
				mustExec(t, ctx, s, `UPDATE characters SET class_id=c.id,faction_id=c.faction_id,level=$3,location_id=$2,
 experience=(SELECT experience_required FROM levels WHERE level=$3)
 FROM classes c WHERE characters.id=2 AND c.id=$1`, classID, in.LocationID, priorLevel)
				mustExec(t, ctx, s, `SELECT grant_starting_weapon(2)`)
				mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id)
 SELECT 2,ability_id FROM class_abilities WHERE class_id=$1 ON CONFLICT DO NOTHING`, classID)
				table, err := db.NewLootRepository(s.pool).ForNPC(ctx, placement, classID)
				itemCode := target.class + reward.suffix
				if err != nil || table == nil || table.DropChanceBP != reward.chance || len(table.Entries) != 1 || table.Entries[0].Item.Code != itemCode {
					t.Fatalf("missing %s trophy reward: %+v, %v", reward.list, table, err)
				}
				f := executionFixture{s: s, ctx: ctx, actor: actor, in: in, r: seededCombatRepository(s.pool, [32]byte{roll.seed})}
				f.abilityID = basicAbilityID(t, ctx, s, 2)
				// Preserve the real cast, transaction, and reward calculation while
				// avoiding a long sequence of cooldown-driven attacks.
				mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
				start, err := f.r.Start(ctx, actor, in)
				if err != nil {
					t.Fatal(err)
				}
				f.battle = start.Battle
				var planned *int
				if err := s.pool.QueryRow(ctx, `SELECT item_template_id FROM battle_loot_rolls WHERE battle_id=$1`, f.battle.ID).Scan(&planned); err != nil || (planned != nil) != roll.drop {
					t.Fatal("incorrect durable loot roll", planned, err)
				}
				if win, err := f.cast("capital-win"); err != nil || win.Battle.Status != combat.Won || int(win.Character.Level) != priorLevel {
					t.Fatal("capital victory", win, err)
				}
				view := f.view(t)
				last := view.Events[len(view.Events)-1]
				if last.Kind != "won" || last.Experience != reward.experience || last.Credits != reward.credits || (last.Loot != nil) != roll.drop {
					t.Fatalf("capital victory rewards: %+v", last)
				}
				if roll.drop && (last.Loot.Template.Code != itemCode || last.Loot.Template.Stats != reward.stats || last.Loot.Template.WeaponDamage != reward.damage) {
					t.Fatalf("wrong trophy in history: %+v", last.Loot)
				}
				f.r = db.NewCombatRepository(s.pool)
				if replay, err := f.cast("capital-win"); err != nil || !replay.Replayed || !reflect.DeepEqual(view.Events, f.view(t).Events) {
					t.Fatal("victory replay changed history", replay, err)
				}
				var earnedXP, credits int64
				var walletEntries, receipts, trophies int
				if err := s.pool.QueryRow(ctx, `SELECT
 (SELECT experience FROM characters WHERE id=2) - (SELECT experience_required FROM levels WHERE level=$3),
 (SELECT balance FROM wallets WHERE character_id=2 AND currency='credits'),
 (SELECT count(*) FROM wallet_entries e JOIN wallets w ON w.id=e.wallet_id WHERE e.source='pve' AND w.character_id=2),
 (SELECT count(*) FROM battle_item_rewards WHERE battle_id=$1),
 (SELECT count(*) FROM character_items i JOIN item_templates t ON t.id=i.item_template_id WHERE i.character_id=2 AND t.code=$2)`,
					f.battle.ID, itemCode, priorLevel).Scan(&earnedXP, &credits, &walletEntries, &receipts, &trophies); err != nil {
					t.Fatal(err)
				}
				wantItems := 0
				if roll.drop {
					wantItems = 1
				}
				if earnedXP != reward.experience || credits != reward.credits || walletEntries != 1 || receipts != wantItems || trophies != wantItems {
					t.Fatalf("durable rewards xp/credits/entries/receipts/items=%d/%d/%d/%d/%d", earnedXP, credits, walletEntries, receipts, trophies)
				}
				if !roll.drop {
					return
				}
				gear := db.NewEquipmentRepository(s.pool)
				before, err := gear.View(ctx, actor, 2)
				if err != nil {
					t.Fatal(err)
				}
				change := equipment.Change{CharacterID: 2, Slot: reward.slot, ItemID: &last.Loot.ItemID, ExpectedRevision: before.Revision}
				if _, err := gear.Change(ctx, actor, change); !errors.Is(err, equipment.ErrLevelRequired) {
					t.Fatalf("level %d equipped level-%d trophy: %v", priorLevel, reward.requiredLevel, err)
				}
				var remainingXP int64
				if err := s.pool.QueryRow(ctx, `SELECT l.experience_required-c.experience FROM levels l, characters c
 WHERE l.level=$1 AND c.id=2`, reward.requiredLevel).Scan(&remainingXP); err != nil {
					t.Fatal(err)
				}
				promotion, err := db.NewProgressionRepository(s.pool).Grant(ctx, progression.Reward{CharacterID: 2, Key: "quest:trophy-level", Experience: remainingXP})
				if err != nil || int(promotion.Change.After.Level) != reward.requiredLevel {
					t.Fatal("promotion to required level", promotion, err)
				}
				worn, err := gear.Change(ctx, actor, change)
				if err != nil || worn.Attributes.WeaponDamage != equippedDamage || worn.Attributes.Equipment != equippedStats ||
					worn.Attributes.HP != before.Attributes.HP+14*reward.stats.Endurance {
					t.Fatal("trophy equipment attributes", worn, err)
				}
			})
		}
	}
}
