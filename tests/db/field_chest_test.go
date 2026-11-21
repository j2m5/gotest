package db_test

import (
	"errors"
	"testing"

	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/inventory"
	"gotest/internal/item"
	"gotest/internal/merchant"
	"gotest/internal/wallet"
)

func TestFieldChestFirstPurchaseUpgradeAndResale(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "field-chest-session")
	const characterID = 2 // The fixture's Jedi Consular, with base HP 100.
	mustExec(t, ctx, s, `UPDATE users SET character_id=$1 WHERE id=1`, characterID)
	mustExec(t, ctx, s, `UPDATE characters SET level=6 WHERE id=$1`, characterID)
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(characterID, wallet.Credits, 100, "field-chest-funds")); err != nil {
		t.Fatal(err)
	}
	shop := merchant.NewService(db.NewMerchantRepository(s.pool))
	catalog, err := shop.Catalog(ctx, actor, characterID)
	if err != nil {
		t.Fatal(err)
	}
	findOffer := func(code string) merchant.Offer {
		t.Helper()
		for _, offer := range catalog.Offers {
			if offer.Template.Code == code {
				return offer
			}
		}
		t.Fatalf("equipment merchant missing %s", code)
		return merchant.Offer{}
	}
	field := findOffer("jedi_consular_field_chest")
	if field.PriceCredits != 20 || field.Template.RequiredLevel != 7 || field.Template.Slot != "chest" || field.Template.Stats != (item.Stats{Mastery: 4, Endurance: 8, Power: 1, ArmorRating: 24}) {
		t.Fatalf("first chest offer: %+v", field)
	}
	// Merchant purchases already allow gear above the buyer's level; wearing it
	// is the level-gated action. Exercise that same rule for this new offer.
	first, err := shop.Purchase(ctx, actor, merchant.PurchaseInput{CharacterID: characterID, OfferID: field.ID, ExpectedPrice: 20, RequestID: "field-chest:first"})
	if err != nil || first.PriceCredits != 20 || first.BalanceAfter != 80 {
		t.Fatalf("first purchase: %+v, %v", first, err)
	}
	gear := equipment.NewService(db.NewEquipmentRepository(s.pool))
	before, err := gear.View(ctx, actor, characterID)
	if err != nil || before.Attributes.HP != 100 {
		t.Fatalf("base equipment: %+v, %v", before, err)
	}
	change := equipment.Change{CharacterID: characterID, Slot: "chest", ItemID: &first.ItemID, ExpectedRevision: before.Revision}
	snapshot := characterStatsSnapshot(t, ctx, s)
	if _, err = gear.Change(ctx, actor, change); !errors.Is(err, equipment.ErrLevelRequired) {
		t.Fatalf("level-six equip: %v", err)
	}
	after, err := gear.View(ctx, actor, characterID)
	if err != nil || after.Revision != before.Revision || after.Attributes != before.Attributes || characterStatsSnapshot(t, ctx, s) != snapshot {
		t.Fatalf("rejected equip changed character or equipment: %+v, %v", after, err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=7 WHERE id=$1`, characterID)
	worn, err := gear.Change(ctx, actor, change)
	if err != nil || worn.Attributes.HP != 212 || worn.Attributes.Equipment != field.Template.Stats {
		t.Fatalf("level-seven chest: %+v, %v", worn, err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=$1`, characterID)
	vendor := findOffer("jedi_consular_vendor_chest")
	upgrade, err := shop.Purchase(ctx, actor, merchant.PurchaseInput{CharacterID: characterID, OfferID: vendor.ID, ExpectedPrice: 30, RequestID: "field-chest:upgrade"})
	if err != nil || upgrade.PriceCredits != 30 || upgrade.BalanceAfter != 50 {
		t.Fatalf("vendor upgrade purchase: %+v, %v", upgrade, err)
	}
	swapped, err := gear.Change(ctx, actor, equipment.Change{CharacterID: characterID, Slot: "chest", ItemID: &upgrade.ItemID, ExpectedRevision: worn.Revision})
	if err != nil || swapped.Attributes.HP != 240 || swapped.Attributes.Equipment != vendor.Template.Stats {
		t.Fatalf("vendor replacement: %+v, %v", swapped, err)
	}
	bag := inventory.NewService(db.NewInventoryRepository(s.pool))
	items, err := bag.List(ctx, actor, characterID, 0)
	if err != nil {
		t.Fatal(err)
	}
	var oldInBag, upgradeWorn bool
	for _, owned := range items.Items {
		switch owned.ID {
		case first.ItemID:
			oldInBag = owned.EquippedSlot == nil && owned.SellPriceCredits == 5
		case upgrade.ItemID:
			upgradeWorn = owned.EquippedSlot != nil && *owned.EquippedSlot == "chest"
		}
	}
	if !oldInBag || !upgradeWorn {
		t.Fatalf("replacement must return the first chest to the bag: %+v", items.Items)
	}
	sold, err := shop.Sell(ctx, actor, merchant.SaleInput{CharacterID: characterID, ItemID: first.ItemID, ExpectedPrice: 5, RequestID: "field-chest:resale"})
	if err != nil || sold.PriceCredits != 5 || sold.BalanceAfter != 55 {
		t.Fatalf("resale to equipment merchant: %+v, %v", sold, err)
	}
	if balance, _ := walletState(t, ctx, s, characterID, wallet.Credits); balance != 55 {
		t.Fatalf("final credits = %d, want 55", balance)
	}
	items, err = bag.List(ctx, actor, characterID, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, owned := range items.Items {
		if owned.ID == first.ItemID {
			t.Fatal("sold field chest remains in inventory")
		}
	}
}
