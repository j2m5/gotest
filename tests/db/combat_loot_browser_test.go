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
	"gotest/tests/testenv"
)

func TestCombatLootBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	f := lootFixture(t, 10000)
	token := strings.Repeat("f", 64)
	f.actor = repositoryActor(t, f.ctx, f.s, 1, auth.TokenDigest(token))
	mustExec(t, f.ctx, f.s, `UPDATE battle_executions SET next_action_at=clock_timestamp()+interval '1 minute' WHERE battle_id=$1`, f.battle.ID)
	h, _ := characterFlowRouter(t, f.s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "loot.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token, strconv.FormatInt(f.battle.ID, 10))
	if err != nil {
		t.Fatalf("loot browser: %v\n%s", err, output)
	}
	lootCounts(t, f, 1)
	t.Log(string(output))
}
