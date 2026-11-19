package db_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/db"
	"gotest/internal/middleware"
	"gotest/internal/wallet"
	"gotest/tests/testenv"
)

func TestMerchantSaleBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, in, buy := saleFixture(t)
	token := strings.Repeat("7", 64)
	actor := repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1`)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "sale.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token)
	if err != nil {
		t.Fatalf("merchant sale browser: %v\n%s", err, output)
	}
	t.Log(string(output))
	var sales, sold, entries int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM merchant_sales),(SELECT count(*) FROM character_items WHERE sold_at IS NOT NULL),(SELECT count(*) FROM wallet_entries WHERE source='merchant_sale')`).Scan(&sales, &sold, &entries); err != nil || sales != 1 || sold != 1 || entries != 1 {
		t.Fatal("duplicate sale", sales, sold, entries, err)
	}
	if balance, _ := walletState(t, ctx, s, 1, wallet.Credits); balance != 77 {
		t.Fatal("sale balance", balance)
	}
	old, err := db.NewMerchantRepository(s.pool).Purchase(ctx, actor, buy)
	if err != nil || !old.Replayed || old.ItemID != in.ItemID {
		t.Fatal("purchase receipt lost", old, err)
	}
	bag, err := db.NewInventoryRepository(s.pool).List(ctx, actor, 1, 0)
	if err != nil || len(bag.Items) != 0 {
		t.Fatal("sold item resurrected", bag, err)
	}
}
