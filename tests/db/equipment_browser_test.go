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

func TestEquipmentBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, _ := merchantFixture(t, 100)
	token := strings.Repeat("e", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	mustExec(t, ctx, s, `UPDATE characters SET level=10 WHERE id=1;
 INSERT INTO character_items(character_id,item_template_id) SELECT 1,id FROM item_templates WHERE code='sith_warrior_starter_chest';
 INSERT INTO character_items(character_id,item_template_id) SELECT 2,id FROM item_templates WHERE code='jedi_consular_vendor_chest'`)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "equipment.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token)
	if err != nil {
		t.Fatalf("equipment browser: %v\n%s", err, output)
	}
	t.Log(string(output))
	var count, hp, revision int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_equipment),hp,equipment_revision FROM characters WHERE id=1`).Scan(&count, &hp, &revision); err != nil || count != 0 || hp != 100 || revision != 3 {
		t.Fatalf("final equipment state: %d %d %d %v", count, hp, revision, err)
	}
}
