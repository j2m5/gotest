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

func TestCraftingGradeTwoBrowser(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, a, _ := merchantFixture(t, 70)
	r := db.NewCraftingRepository(s.pool)
	for _, p := range []string{"artifice", "archaeology", "treasure_hunting"} {
		craftLearn(t, r, s, ctx, a, "profession", p)
	}
	craftLearn(t, r, s, ctx, a, "recipe", "artifice_trainer")
	mustExec(t, ctx, s, `UPDATE character_professions SET skill=2 WHERE character_id=1;
 UPDATE characters SET level=15,experience=(SELECT experience_required FROM levels WHERE level=15) WHERE id=1;
 INSERT INTO character_materials(character_id,material_id,quantity) SELECT 1,id,2 FROM craft_materials WHERE code='fire_node';
 UPDATE craft_missions SET duration_seconds=1,min_yield=4,max_yield=4,discovery_bp=10000 WHERE grade=2;
 UPDATE craft_recipes SET duration_seconds=1 WHERE grade=2`)
	token := strings.Repeat("c", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(handler)
	defer server.Close()
	runCtx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(runCtx, browser, profile, filepath.Join("..", "frontend", "crafting-grade-two.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token)
	if err != nil {
		t.Fatalf("grade 2 browser: %v\n%s", err, output)
	}
	balance, _ := walletState(t, ctx, s, 1, wallet.Credits)
	var delivered int
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM character_items i JOIN item_templates t ON t.id=i.item_template_id
 WHERE i.character_id=1 AND t.code='craft_artifice_grade2_trainer_sith_warrior'`).Scan(&delivered)
	if err != nil || balance != 7 || delivered != 1 {
		t.Fatal(balance, delivered, err)
	}
}
