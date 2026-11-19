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

func TestEarlyWeaponBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, _ := merchantFixture(t, 25)
	token := strings.Repeat("d", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	mustExec(t, ctx, s, `UPDATE characters SET level=5 WHERE id=1`)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "early-weapons.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token)
	if err != nil {
		t.Fatalf("early weapon browser: %v\n%s", err, output)
	}
	t.Log(string(output))
	merchantState(t, ctx, s, 0, 1, 1)
	var code string
	if err := s.pool.QueryRow(ctx, `SELECT t.code FROM character_equipment e JOIN character_items i ON i.id=e.item_id JOIN item_templates t ON t.id=i.item_template_id WHERE e.character_id=1 AND e.slot_code='main_hand'`).Scan(&code); err != nil || code != "sith_warrior_field_weapon" {
		t.Fatal("level-five main hand", code, err)
	}
}
