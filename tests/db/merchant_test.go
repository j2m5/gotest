package db_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/merchant"
	"gotest/internal/wallet"
)

const merchantMigration = "20261113000300_merchants_inventory"

func merchantFixture(t *testing.T, credits int64) (*testStorage, context.Context, character.Actor, merchant.PurchaseInput) {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	actor := repositoryActor(t, ctx, s, 1, "merchant-session")
	mustExec(t, ctx, s, `UPDATE users SET character_id=1 WHERE id=1`)
	if credits > 0 {
		if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, credits, "merchant-funds")); err != nil {
			t.Fatal(err)
		}
	}
	in := merchant.PurchaseInput{CharacterID: 1, ExpectedPrice: 30, RequestID: "purchase:one"}
	if err := s.pool.QueryRow(ctx, `SELECT o.id FROM merchant_offers o JOIN item_templates t ON t.id=o.item_template_id WHERE t.code='sith_warrior_vendor_chest'`).Scan(&in.OfferID); err != nil {
		t.Fatal(err)
	}
	return s, ctx, actor, in
}

func merchantState(t *testing.T, ctx context.Context, s *testStorage, credits int64, items, receipts int) {
	t.Helper()
	balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
	var gotItems, gotReceipts int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_items),(SELECT count(*) FROM merchant_purchases)`).Scan(&gotItems, &gotReceipts); err != nil {
		t.Fatal(err)
	}
	if balance != credits || gotItems != items || gotReceipts != receipts {
		t.Fatalf("state credits/items/receipts=%d/%d/%d, want %d/%d/%d", balance, gotItems, gotReceipts, credits, items, receipts)
	}
}

func TestMerchantPurchaseIsAtomicAndReplaysOriginalReceipt(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 100)
	service := merchant.NewService(db.NewMerchantRepository(s.pool))
	first, err := service.Purchase(ctx, actor, in)
	if err != nil || first.Replayed || first.BalanceAfter != 70 || first.PriceCredits != 30 || first.ItemID <= 0 {
		t.Fatalf("purchase: %+v %v", first, err)
	}
	// A subsequent price/availability/name change must not break a committed retry.
	mustExec(t, ctx, s, `UPDATE merchant_offers SET active=false,price_credits=99 WHERE id=$1`, in.OfferID)
	mustExec(t, ctx, s, `UPDATE merchants SET active=false; UPDATE item_templates SET name='Новое название' WHERE code='sith_warrior_vendor_chest'`)
	if _, err = db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, 5, "after-purchase")); err != nil {
		t.Fatal(err)
	}
	again, err := merchant.NewService(db.NewMerchantRepository(s.pool)).Purchase(ctx, actor, in)
	if err != nil || !again.Replayed || again.PurchaseID != first.PurchaseID || again.ItemID != first.ItemID || again.BalanceAfter != 70 {
		t.Fatalf("replay: %+v %v", again, err)
	}
	changed := in
	changed.ExpectedPrice = 99
	if _, err = service.Purchase(ctx, actor, changed); !errors.Is(err, merchant.ErrConflict) {
		t.Fatalf("reused payload: %v", err)
	}
	merchantState(t, ctx, s, 75, 1, 1)
	// Receipts cannot be rewritten or deleted to reopen an old command.
	for _, query := range []string{`UPDATE merchant_purchases SET price_credits=1`, `DELETE FROM merchant_purchases`, `DELETE FROM character_items`} {
		if _, err = s.pool.Exec(ctx, query); err == nil {
			t.Fatalf("allowed receipt/item destruction: %s", query)
		}
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=NULL WHERE id=1; DELETE FROM characters WHERE id=1`)
	var n int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_items)+(SELECT count(*) FROM merchant_purchases)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("owner cascade: %d %v", n, err)
	}
}

func TestMerchantRejectsUnavailableForeignPriceAndFunds(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 0)
	service := merchant.NewService(db.NewMerchantRepository(s.pool))
	if _, err := service.Purchase(ctx, actor, in); !errors.Is(err, wallet.ErrInsufficientFunds) {
		t.Fatalf("funds: %v", err)
	}
	wrong := in
	wrong.ExpectedPrice = 1
	if _, err := service.Purchase(ctx, actor, wrong); !errors.Is(err, merchant.ErrPriceChanged) {
		t.Fatalf("price: %v", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT o.id FROM merchant_offers o JOIN item_templates t ON t.id=o.item_template_id WHERE t.code='bounty_hunter_vendor_chest'`).Scan(&wrong.OfferID); err != nil {
		t.Fatal(err)
	}
	wrong.ExpectedPrice = 30
	if _, err := service.Purchase(ctx, actor, wrong); !errors.Is(err, merchant.ErrOfferUnavailable) {
		t.Fatalf("class: %v", err)
	}
	mustExec(t, ctx, s, `UPDATE merchant_offers SET active=false WHERE id=$1`, in.OfferID)
	if _, err := service.Purchase(ctx, actor, in); !errors.Is(err, merchant.ErrOfferUnavailable) {
		t.Fatalf("inactive: %v", err)
	}
	merchantState(t, ctx, s, 0, 0, 0)
}

func TestMerchantRollsBackDebitWhenItemOrReceiptCannotBeSaved(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 100)
	service := merchant.NewService(db.NewMerchantRepository(s.pool))
	mustExec(t, ctx, s, `CREATE FUNCTION fail_purchase_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected purchase failure'; END $$`)
	for _, table := range []string{"character_items", "merchant_purchases"} {
		mustExec(t, ctx, s, `CREATE TRIGGER fail_purchase BEFORE INSERT ON `+table+` FOR EACH ROW EXECUTE FUNCTION fail_purchase_insert()`)
		if _, err := service.Purchase(ctx, actor, in); err == nil {
			t.Fatalf("failure missing for %s", table)
		}
		merchantState(t, ctx, s, 100, 0, 0)
		if _, count := walletState(t, ctx, s, 1, wallet.Credits); count != 1 {
			t.Fatal("debit escaped rollback")
		}
		mustExec(t, ctx, s, `DROP TRIGGER fail_purchase ON `+table)
	}
	if _, err := service.Purchase(ctx, actor, in); err != nil {
		t.Fatal(err)
	}
	merchantState(t, ctx, s, 70, 1, 1)
}

func TestMerchantConcurrentRetriesAndOverspending(t *testing.T) {
	for _, sameKey := range []bool{true, false} {
		t.Run(fmt.Sprint(sameKey), func(t *testing.T) {
			s, ctx, actor, in := merchantFixture(t, 50)
			service := merchant.NewService(db.NewMerchantRepository(s.pool))
			type outcome struct {
				result *merchant.PurchaseResult
				err    error
			}
			start, done := make(chan struct{}), make(chan outcome, 8)
			for i := range 8 {
				go func() {
					<-start
					cmd := in
					if !sameKey {
						cmd.RequestID = fmt.Sprintf("buy:%d", i)
					}
					result, err := service.Purchase(ctx, actor, cmd)
					done <- outcome{result, err}
				}()
			}
			close(start)
			fresh, replays, poor := 0, 0, 0
			for range 8 {
				r := <-done
				switch {
				case errors.Is(r.err, wallet.ErrInsufficientFunds):
					poor++
				case r.err != nil:
					t.Fatal(r.err)
				case r.result.Replayed:
					replays++
				default:
					fresh++
				}
			}
			if fresh != 1 || (sameKey && replays != 7) || (!sameKey && poor != 7) {
				t.Fatalf("fresh/replays/poor=%d/%d/%d", fresh, replays, poor)
			}
			merchantState(t, ctx, s, 20, 1, 1)
		})
	}
}

func TestMerchantRechecksSessionAfterWalletWait(t *testing.T) {
	s, ctx, actor, in := merchantFixture(t, 100)
	blocker, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(ctx)
	var pid int
	if err = blocker.QueryRow(ctx, `SELECT pg_backend_pid() FROM wallets WHERE character_id=1 FOR UPDATE`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := db.NewMerchantRepository(s.pool).Purchase(ctx, actor, in); done <- err }()
	awaitResetUserLock(t, ctx, s, pid, done)
	mustExec(t, ctx, s, `UPDATE sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE user_id=1`)
	if err = blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("stale session: %v", err)
	}
	merchantState(t, ctx, s, 100, 0, 0)
}

func TestMerchantBattleRejectsNewPurchaseButAllowsReceiptReplay(t *testing.T) {
	s, ctx, actor, _, battleIn := combatFixture(t)
	service := merchant.NewService(db.NewMerchantRepository(s.pool))
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(2, wallet.Credits, 100, "funds")); err != nil {
		t.Fatal(err)
	}
	catalog, err := service.Catalog(ctx, actor, 2)
	if err != nil || len(catalog.Offers) != 4 {
		t.Fatalf("catalog: %+v %v", catalog, err)
	}
	in := merchant.PurchaseInput{CharacterID: 2, OfferID: catalog.Offers[0].ID, ExpectedPrice: catalog.Offers[0].PriceCredits, RequestID: "before-battle"}
	first, err := service.Purchase(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	startBattle(t, ctx, s, actor, battleIn)
	replay, err := service.Purchase(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.ItemID != first.ItemID {
		t.Fatalf("battle replay: %+v %v", replay, err)
	}
	in.RequestID = "during-battle"
	if _, err = service.Purchase(ctx, actor, in); !errors.Is(err, combat.ErrInBattle) {
		t.Fatalf("battle purchase: %v", err)
	}
}
