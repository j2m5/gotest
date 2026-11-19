package db_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/middleware"
	"gotest/tests/testenv"
)

func TestMerchantBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, _ := merchantFixture(t, 100)
	token := strings.Repeat("e", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	// Existing instances exercise keyset paging after a real browser purchase.
	mustExec(t, ctx, s, `INSERT INTO character_items(character_id,item_template_id)
 SELECT 1,t.id FROM item_templates t CROSS JOIN generate_series(1,21) WHERE t.code='sith_warrior_vendor_feet'`)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "merchant.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token)
	if err != nil {
		t.Fatalf("merchant browser: %v\n%s", err, output)
	}
	t.Log(string(output))
	merchantState(t, ctx, s, 70, 22, 1)
}
