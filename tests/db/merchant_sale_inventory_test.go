package db_test

import (
	"fmt"
	"reflect"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/merchant"
	"gotest/internal/wallet"
)

func TestMerchantSaleLootReplayKeepsSoldItemOutOfInventory(t *testing.T) {
	f := lootFixture(t, 10000)
	if result, err := f.cast("loot-to-sell"); err != nil || result.Battle.Status != combat.Won {
		t.Fatal(result, err)
	}
	events := f.view(t).Events
	bag, err := db.NewInventoryRepository(f.s.pool).List(f.ctx, f.actor, f.in.CharacterID, 0)
	if err != nil || len(bag.Items) != 1 || bag.Items[0].SellPriceCredits <= 0 {
		t.Fatal(bag, err)
	}
	owned := bag.Items[0]
	if _, err = db.NewMerchantRepository(f.s.pool).Sell(f.ctx, f.actor, merchant.SaleInput{CharacterID: f.in.CharacterID, ItemID: owned.ID, ExpectedPrice: owned.SellPriceCredits, RequestID: "sell-loot"}); err != nil {
		t.Fatal(err)
	}
	f.r = db.NewCombatRepository(f.s.pool)
	if result, err := f.cast("loot-to-sell"); err != nil || !result.Replayed {
		t.Fatal("win replay", result, err)
	}
	if !reflect.DeepEqual(events, f.view(t).Events) {
		t.Fatal("sold item altered battle journal")
	}
	bag, err = db.NewInventoryRepository(f.s.pool).List(f.ctx, f.actor, f.in.CharacterID, 0)
	if err != nil || len(bag.Items) != 0 {
		t.Fatal("loot resurrected", bag, err)
	}
	var rewardID int64
	if err = f.s.pool.QueryRow(f.ctx, `SELECT item_id FROM battle_item_rewards WHERE battle_id=$1`, f.battle.ID).Scan(&rewardID); err != nil || rewardID != owned.ID {
		t.Fatal("origin lost", rewardID, err)
	}
}

func TestMerchantSaleInventoryPagingSkipsSoldInstances(t *testing.T) {
	s, ctx, actor, _, _ := saleFixture(t)
	mustExec(t, ctx, s, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 1,t.id FROM item_templates t CROSS JOIN generate_series(1,23) WHERE t.code='sith_warrior_vendor_chest'`)
	rows, err := s.pool.Query(ctx, `SELECT id FROM character_items ORDER BY id DESC LIMIT 3`)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if _, err = db.NewMerchantRepository(s.pool).Sell(ctx, actor, merchant.SaleInput{CharacterID: 1, ItemID: id, ExpectedPrice: 7, RequestID: fmt.Sprintf("page-sale:%d", id)}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || len(first.Items) != 20 || first.NextCursor == nil {
		t.Fatal(first, err)
	}
	second, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, first.Items[19].ID)
	if err != nil || len(second.Items) != 1 || second.NextCursor != nil {
		t.Fatal(second, err)
	}
	seen := map[int64]bool{}
	for _, entry := range append(first.Items, second.Items...) {
		if seen[entry.ID] {
			t.Fatal("duplicate page entry", entry.ID)
		}
		seen[entry.ID] = true
		for _, soldID := range ids {
			if entry.ID == soldID {
				t.Fatal("sold item on page", entry.ID)
			}
		}
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 91 {
		t.Fatal("unexpected balance", balance)
	}
}

func TestMerchantSaleSoldMarkerRequiresReceipt(t *testing.T) {
	s, ctx, _, in, _ := saleFixture(t)
	if _, err := s.pool.Exec(ctx, `UPDATE character_items SET sold_at=clock_timestamp() WHERE id=$1`, in.ItemID); err == nil {
		t.Fatal("sold marker committed without receipt")
	}
	var sold bool
	if err := s.pool.QueryRow(ctx, `SELECT sold_at IS NOT NULL FROM character_items WHERE id=$1`, in.ItemID).Scan(&sold); err != nil || sold {
		t.Fatal("failed marker persisted", sold, err)
	}
}
