package db_test

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/merchant"
	"gotest/internal/wallet"
)

const merchantSalesMigration = "20261116000300_merchant_sales"

func saleFixture(t *testing.T) (*testStorage, context.Context, character.Actor, merchant.SaleInput, merchant.PurchaseInput) {
	t.Helper()
	s, ctx, actor, buy := merchantFixture(t, 100)
	purchased, err := db.NewMerchantRepository(s.pool).Purchase(ctx, actor, buy)
	if err != nil {
		t.Fatal(err)
	}
	return s, ctx, actor, merchant.SaleInput{CharacterID: 1, ItemID: purchased.ItemID, ExpectedPrice: 7, RequestID: "sale:first"}, buy
}

func TestMerchantSaleAtomicReceiptAndOldPurchaseReplay(t *testing.T) {
	s, ctx, actor, in, buy := saleFixture(t)
	r := db.NewMerchantRepository(s.pool)
	before, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || len(before.Items) != 1 || before.Items[0].SellPriceCredits != 7 {
		t.Fatal(before, err)
	}
	result, err := r.Sell(ctx, actor, in)
	if err != nil || result.Replayed || result.ItemID != in.ItemID || result.SaleID <= 0 || result.PriceCredits != 7 || result.BalanceAfter != 77 {
		t.Fatal(result, err)
	}
	mustExec(t, ctx, s, `UPDATE merchant_buy_prices SET active=false,price_credits=99; UPDATE merchants SET active=false`)
	again, err := db.NewMerchantRepository(s.pool).Sell(ctx, actor, in)
	if err != nil || !again.Replayed || again.SaleID != result.SaleID || again.ItemID != in.ItemID || again.BalanceAfter != 77 {
		t.Fatal("replay changed sale", again, err)
	}
	old, err := r.Purchase(ctx, actor, buy)
	if err != nil || !old.Replayed || old.ItemID != in.ItemID {
		t.Fatal("old purchase receipt lost", old, err)
	}
	bag, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || len(bag.Items) != 0 {
		t.Fatal("sold item resurrected", bag, err)
	}
	var items, sales, ledger int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_items WHERE sold_at IS NOT NULL),(SELECT count(*) FROM merchant_sales),(SELECT count(*) FROM wallet_entries WHERE source='merchant_sale')`).Scan(&items, &sales, &ledger); err != nil || items != 1 || sales != 1 || ledger != 1 {
		t.Fatal(items, sales, ledger, err)
	}
	wrong := in
	wrong.ExpectedPrice++
	if _, err = r.Sell(ctx, actor, wrong); !errors.Is(err, merchant.ErrSaleConflict) {
		t.Fatal("changed replay accepted", err)
	}
	wrong = in
	wrong.RequestID = "new-sale"
	if _, err = r.Sell(ctx, actor, wrong); !errors.Is(err, merchant.ErrItemUnavailable) {
		t.Fatal("sold twice", err)
	}
	// Identity stays in storage, but it cannot be equipped or revived.
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1`)
	if _, err = db.NewEquipmentRepository(s.pool).Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &in.ItemID}); !errors.Is(err, equipment.ErrItemNotFound) {
		t.Fatal("equipped sold item", err)
	}
	for _, query := range []string{`UPDATE character_items SET sold_at=NULL WHERE id=$1`, `DELETE FROM merchant_sales WHERE item_id=$1`, `DELETE FROM character_items WHERE id=$1`, `INSERT INTO character_equipment(character_id,slot_code,item_id) VALUES(1,'chest',$1)`} {
		if _, err = s.pool.Exec(ctx, query, in.ItemID); err == nil {
			t.Fatal("sold history guard missing", query)
		}
	}
}

func TestMerchantSaleConcurrentCommandsCreditOnce(t *testing.T) {
	for _, sameKey := range []bool{true, false} {
		t.Run(map[bool]string{true: "same key", false: "different keys"}[sameKey], func(t *testing.T) {
			s, ctx, actor, in, _ := saleFixture(t)
			r := db.NewMerchantRepository(s.pool)
			results := make(chan error, 2)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for i := range 2 {
				next := in
				if !sameKey && i == 1 {
					next.RequestID = "sale:other"
				}
				wg.Go(func() { <-start; _, err := r.Sell(ctx, actor, next); results <- err })
			}
			close(start)
			wg.Wait()
			close(results)
			rejected := 0
			for err := range results {
				if errors.Is(err, merchant.ErrItemUnavailable) {
					rejected++
				} else if err != nil {
					t.Fatal(err)
				}
			}
			if (sameKey && rejected != 0) || (!sameKey && rejected != 1) {
				t.Fatal("wrong race result", rejected)
			}
			balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
			var n int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM merchant_sales`).Scan(&n); err != nil || n != 1 || balance != 77 {
				t.Fatal(balance, n, err)
			}
		})
	}
}

func TestMerchantSaleRollbackAndOverflowLeaveItemAvailable(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	r := db.NewMerchantRepository(s.pool)
	mustExec(t, ctx, s, `CREATE FUNCTION fail_sale() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected sale failure'; END $$;
 CREATE TRIGGER fail_sale BEFORE INSERT ON merchant_sales FOR EACH ROW EXECUTE FUNCTION fail_sale()`)
	if _, err := r.Sell(ctx, actor, in); err == nil {
		t.Fatal("failure missing")
	}
	var sold bool
	var receipts, entries int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT sold_at IS NOT NULL FROM character_items WHERE id=$1),(SELECT count(*) FROM merchant_sales),(SELECT count(*) FROM wallet_entries WHERE source='merchant_sale')`, in.ItemID).Scan(&sold, &receipts, &entries); err != nil || sold || receipts != 0 || entries != 0 {
		t.Fatal("partial sale", sold, receipts, entries, err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 70 {
		t.Fatal("partial credit", balance)
	}
	mustExec(t, ctx, s, `DROP TRIGGER fail_sale ON merchant_sales; UPDATE wallets SET balance=9223372036854775807 WHERE character_id=1 AND currency='credits'`)
	if _, err := r.Sell(ctx, actor, in); !errors.Is(err, wallet.ErrOverflow) {
		t.Fatal("overflow", err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != math.MaxInt64 {
		t.Fatal(balance)
	}
	bag, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || len(bag.Items) != 1 {
		t.Fatal("lost item after failure", bag, err)
	}
	mustExec(t, ctx, s, `UPDATE wallets SET balance=70 WHERE character_id=1 AND currency='credits'`)
	if result, err := r.Sell(ctx, actor, in); err != nil || result.BalanceAfter != 77 {
		t.Fatal(result, err)
	}
}

func TestMerchantSaleRejectsForeignWornUnavailableAndStaleQuotes(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	r := db.NewMerchantRepository(s.pool)
	wrong := in
	wrong.ExpectedPrice = 1
	if _, err := r.Sell(ctx, actor, wrong); !errors.Is(err, merchant.ErrPriceChanged) {
		t.Fatal("forged price", err)
	}
	wrong = in
	if err := s.pool.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) SELECT 2,id FROM item_templates WHERE code='jedi_consular_vendor_chest' RETURNING id`).Scan(&wrong.ItemID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Sell(ctx, actor, wrong); !errors.Is(err, merchant.ErrItemUnavailable) {
		t.Fatal("foreign item", err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1`)
	worn, err := db.NewEquipmentRepository(s.pool).Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &in.ItemID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Sell(ctx, actor, in); !errors.Is(err, merchant.ErrItemEquipped) {
		t.Fatal("worn sold", err)
	}
	bag, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || bag.Items[0].SellPriceCredits != 0 {
		t.Fatal("worn quote", bag, err)
	}
	if _, err = db.NewEquipmentRepository(s.pool).Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ExpectedRevision: worn.Revision}); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE merchant_buy_prices SET active=false`)
	if _, err = r.Sell(ctx, actor, in); !errors.Is(err, merchant.ErrItemUnavailable) {
		t.Fatal("inactive price", err)
	}
	mustExec(t, ctx, s, `UPDATE merchant_buy_prices SET active=true; UPDATE merchants SET active=false`)
	if _, err = r.Sell(ctx, actor, in); !errors.Is(err, merchant.ErrUnavailable) {
		t.Fatal("inactive merchant", err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 70 {
		t.Fatal(balance)
	}
}

func TestMerchantSaleEquipRaceHasOneValidOutcome(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1`)
	errs := make(chan error, 2)
	start := make(chan struct{})
	go func() { <-start; _, err := db.NewMerchantRepository(s.pool).Sell(ctx, actor, in); errs <- err }()
	go func() {
		<-start
		_, err := db.NewEquipmentRepository(s.pool).Change(ctx, actor, equipment.Change{CharacterID: 1, Slot: "chest", ItemID: &in.ItemID})
		errs <- err
	}()
	close(start)
	for range 2 {
		err := <-errs
		if err != nil && !errors.Is(err, merchant.ErrItemEquipped) && !errors.Is(err, equipment.ErrItemNotFound) {
			t.Fatal(err)
		}
	}
	var sold, worn bool
	if err := s.pool.QueryRow(ctx, `SELECT sold_at IS NOT NULL,EXISTS(SELECT 1 FROM character_equipment WHERE item_id=$1) FROM character_items WHERE id=$1`, in.ItemID).Scan(&sold, &worn); err != nil || sold == worn {
		t.Fatal("invalid race state", sold, worn, err)
	}
	balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
	if sold && balance != 77 || worn && balance != 70 {
		t.Fatal("invalid race balance", balance)
	}
}

func TestMerchantSaleSelectedActorAndCombatGuards(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	r := db.NewMerchantRepository(s.pool)
	mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
	if _, err := r.Sell(ctx, actor, in); !errors.Is(err, character.ErrSelectionChanged) {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=1 WHERE id=1`)
	loc := locationAt(t, ctx, s, "korriban", 1)
	var spawn int
	if err := s.pool.QueryRow(ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 ORDER BY s.id LIMIT 1`, loc).Scan(&spawn); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=1`, loc)
	if _, err := db.NewCombatRepository(s.pool).Start(ctx, actor, combat.StartInput{CharacterID: 1, LocationID: loc, NPCSpawnID: spawn, Key: "block-sale"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Sell(ctx, actor, in); !errors.Is(err, combat.ErrInBattle) {
		t.Fatal("sale in combat", err)
	}
	mustExec(t, ctx, s, `DELETE FROM sessions WHERE user_id=1`)
	if _, err := r.Sell(ctx, actor, in); !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatal("revoked actor", err)
	}
}
