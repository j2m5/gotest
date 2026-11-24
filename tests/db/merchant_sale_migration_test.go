package db_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotest/internal/db"
	"gotest/internal/seed"
	"gotest/internal/wallet"
)

func TestMerchantSaleMigrationRoundTripPreservesExistingState(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, merchantSalesMigration)
	mustExec(t, ctx, s, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 1,id FROM item_templates WHERE code='sith_warrior_starter_chest'`)
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(1, wallet.Credits, 123, "before-sales")); err != nil {
		t.Fatal(err)
	}
	const snapshot = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM users t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM characters t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallets t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallet_entries t),
 (SELECT jsonb_agg(to_jsonb(t)-'sold_at' ORDER BY id) FROM character_items t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, merchantSalesMigration+"."+direction+".sql")
		if err := s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || before != after {
			t.Fatalf("%s changed existing state: before=%s after=%s err=%v", direction, before, after, err)
		}
		if direction == "up" {
			var sold int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM character_items WHERE sold_at IS NOT NULL`).Scan(&sold); err != nil || sold != 0 {
				t.Fatalf("old items marked sold: %d %v", sold, err)
			}
		}
	}
	// Apply only the new seed after the new tables exist.
	files, err := filepath.Glob(filepath.Join("..", "..", "seeds", "25_*.sql"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	seedDir := t.TempDir()
	contents, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(seedDir, filepath.Base(files[0])), contents, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = seed.Run(ctx, s.pool, seedDir); err != nil {
		t.Fatal(err)
	}
	var prices int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM merchant_buy_prices`).Scan(&prices); err != nil || prices != 48 {
		t.Fatal(prices, err)
	}
}

func TestMerchantSaleSeedPricesAndManualEditsSurviveFullReseed(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	rows, err := s.pool.Query(ctx, `SELECT t.required_level,t.quality,t.slot,p.price_credits,count(*)
 FROM merchant_buy_prices p JOIN item_templates t ON t.id=p.item_template_id
 GROUP BY t.required_level,t.quality,t.slot,p.price_credits`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type tier struct {
		level         int
		quality, slot string
	}
	wants := map[tier]int64{
		{5, "premium", "main_hand"}: 6, {5, "prototype", "main_hand"}: 9, {7, "premium", "chest"}: 5,
		{10, "premium", "chest"}: 7, {10, "premium", "hands"}: 5, {10, "premium", "feet"}: 5,
		{10, "prototype", "chest"}: 12, {10, "prototype", "hands"}: 8, {10, "prototype", "feet"}: 8,
		{15, "premium", "main_hand"}: 18, {15, "prototype", "main_hand"}: 25, {15, "prototype", "wrists"}: 12,
		{20, "prototype", "main_hand"}: 35, {20, "prototype", "waist"}: 20,
		{25, "prototype", "legs"}: 25, {25, "prototype", "head"}: 30,
		{30, "prototype", "main_hand"}: 50, {30, "prototype", "hands"}: 40,
		{35, "prototype", "feet"}: 45, {35, "prototype", "chest"}: 50,
		{40, "prototype", "wrists"}: 55, {40, "prototype", "waist"}: 60,
		{45, "prototype", "legs"}: 65, {45, "prototype", "head"}: 70,
	}
	groups := 0
	for rows.Next() {
		var key tier
		var price int64
		var count int
		if err = rows.Scan(&key.level, &key.quality, &key.slot, &price, &count); err != nil {
			t.Fatal(err)
		}
		want, ok := wants[key]
		wantCount := 8
		if key == (tier{15, "premium", "main_hand"}) {
			wantCount = 16 // Both field and swift weapons are sold for each class.
		}
		if !ok || price != want || count != wantCount {
			t.Fatalf("unexpected buy price for %+v: %d x%d", key, price, count)
		}
		groups++
	}
	if err = rows.Err(); err != nil || groups != len(wants) {
		t.Fatal(groups, err)
	}
	mustExec(t, ctx, s, `UPDATE merchant_buy_prices SET active=false,price_credits=99
 WHERE item_template_id IN (SELECT id FROM item_templates WHERE code IN (
 'sith_warrior_vendor_chest','sith_warrior_trophy_weapon','sith_warrior_field_chest',
 'sith_warrior_trophy_gloves_30','sith_warrior_trophy_boots_35','sith_warrior_trophy_chest_35',
 'sith_warrior_trophy_legs_45','sith_warrior_trophy_helmet_45'))`)
	const snapshot = `SELECT jsonb_agg(to_jsonb(t) ORDER BY merchant_id,item_template_id)::text FROM merchant_buy_prices t`
	var before, after string
	if err = s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err = seed.Run(ctx, s.pool, filepath.Join("..", "..", "seeds")); err != nil {
			t.Fatal(err)
		}
		if err = s.pool.QueryRow(ctx, snapshot).Scan(&after); err != nil || after != before {
			t.Fatalf("reseed changed buy prices: before=%s after=%s err=%v", before, after, err)
		}
	}
}

func TestMerchantSaleDowngradeRejectsReceiptsWithoutStateLoss(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	if _, err := db.NewMerchantRepository(s.pool).Sell(ctx, actor, in); err != nil {
		t.Fatal(err)
	}
	const snapshot = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM character_items t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM merchant_purchases t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM merchant_sales t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallets t),
 (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM wallet_entries t))::text`
	var before, after string
	if err := s.pool.QueryRow(ctx, snapshot).Scan(&before); err != nil {
		t.Fatal(err)
	}
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err = conn.Exec(ctx, migrationSQL(t, merchantSalesMigration+".down.sql")); err == nil || !strings.Contains(err.Error(), "cannot remove merchant sale history") {
		t.Fatalf("unsafe downgrade accepted: %v", err)
	}
	if _, err = conn.Exec(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if err = conn.QueryRow(ctx, snapshot).Scan(&after); err != nil || after != before {
		t.Fatalf("failed downgrade changed state: before=%s after=%s err=%v", before, after, err)
	}
}

func TestMerchantSaleOwnerDeletionCascadesSoldPurchaseAndWalletHistory(t *testing.T) {
	s, ctx, actor, in, _ := saleFixture(t)
	if _, err := db.NewMerchantRepository(s.pool).Sell(ctx, actor, in); err != nil {
		t.Fatal(err)
	}
	// Keep a second owner's funds to catch an overbroad history cascade.
	if _, err := db.NewWalletRepository(s.pool).Apply(ctx, walletOperation(2, wallet.Credits, 11, "other-owner")); err != nil {
		t.Fatal(err)
	}
	var walletID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM wallets WHERE character_id=1 AND currency='credits'`).Scan(&walletID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=NULL WHERE id=1; DELETE FROM characters WHERE id=1`)
	var characters, items, purchases, sales, wallets, entries int
	if err := s.pool.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM characters WHERE id=1),
 (SELECT count(*) FROM character_items WHERE character_id=1),
 (SELECT count(*) FROM merchant_purchases WHERE character_id=1),
 (SELECT count(*) FROM merchant_sales WHERE character_id=1),
 (SELECT count(*) FROM wallets WHERE character_id=1),
 (SELECT count(*) FROM wallet_entries WHERE wallet_id=$1)`, walletID).Scan(&characters, &items, &purchases, &sales, &wallets, &entries); err != nil || characters+items+purchases+sales+wallets+entries != 0 {
		t.Fatal("owner cascade retained state", characters, items, purchases, sales, wallets, entries, err)
	}
	if balance, count := walletState(t, ctx, s, 2, wallet.Credits); balance != 11 || count != 1 {
		t.Fatalf("other owner's wallet changed: balance=%d entries=%d", balance, count)
	}
}
