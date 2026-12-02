package db_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/middleware"
	"gotest/internal/wallet"
	"gotest/tests/testenv"
)

func TestCraftingBrowserFromTrainerToEquipment(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, _ := merchantFixture(t, 28)
	token := strings.Repeat("f", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	mustExec(t, ctx, s, `UPDATE characters SET level=5 WHERE id=1;
 UPDATE craft_missions SET duration_seconds=CASE WHEN code='collect_rubat' THEN 5 ELSE 1 END,
 min_yield=CASE WHEN code='collect_rubat' THEN 4 ELSE 2 END,max_yield=CASE WHEN code='collect_rubat' THEN 4 ELSE 2 END,discovery_bp=10000;
 UPDATE craft_recipes SET duration_seconds=1`)
	var location, spawn int
	if err := s.pool.QueryRow(ctx, `SELECT c.location_id,s.id FROM characters c JOIN location_npcs n ON n.location_id=c.location_id JOIN npc_spawns s ON s.location_npc_id=n.id WHERE c.id=1 ORDER BY s.id LIMIT 1`).Scan(&location, &spawn); err != nil {
		t.Fatal(err)
	}
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(handler)
	defer server.Close()
	runCtx, cancel := context.WithTimeout(context.Background(), 70*time.Second)
	defer cancel()
	dir := t.TempDir()
	output, err := runCombatBrowserDriver(runCtx, browser, dir, filepath.Join("..", "frontend", "crafting.browser.mjs"), server.URL, browser, dir, middleware.SessionCookie, token, strconv.Itoa(location), strconv.Itoa(spawn))
	if err != nil {
		t.Fatalf("crafting browser: %v\n%s", err, output)
	}
	balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
	var equipped string
	var missions, learned int
	err = s.pool.QueryRow(ctx, `SELECT t.code,(SELECT count(*) FROM craft_jobs WHERE mission_id IS NOT NULL AND price_credits=5 AND completed_at IS NOT NULL),
 (SELECT count(*) FROM character_recipes WHERE character_id=1) FROM character_equipment e JOIN character_items i ON i.id=e.item_id JOIN item_templates t ON t.id=i.item_template_id WHERE e.character_id=1 AND e.slot_code='main_hand'`).Scan(&equipped, &missions, &learned)
	if err != nil || equipped != "craft_artifice_trainer_sith_warrior" || missions != 2 || learned != 2 || balance != 0 {
		t.Fatal(equipped, missions, learned, balance, err)
	}
	var otherVariant int
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM character_items i JOIN item_templates t ON t.id=i.item_template_id
 WHERE i.character_id=1 AND t.code='craft_artifice_trainer_jedi_consular'`).Scan(&otherVariant)
	if err != nil || otherVariant != 1 {
		t.Fatalf("chosen class variant %d, %v", otherVariant, err)
	}
}
