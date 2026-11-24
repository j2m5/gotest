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

func TestSecondaryCombatBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx, _, _, in := combatFixture(t)
	token := strings.Repeat("f", 64)
	actor := repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=2`)
	mustExec(t, ctx, s, `UPDATE characters SET accuracy=100,alacrity=160,critical=200,defense=50,shield=120,absorption=200 WHERE id=2`)
	r := seededCombatRepository(s.pool, combatSeedFor(t, "critical"))
	start, err := r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE battle_executions SET next_action_at=clock_timestamp()+interval '1 minute' WHERE battle_id=$1`, start.Battle.ID)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(h)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "secondary.browser.mjs"), server.URL, browser, profile, middleware.SessionCookie, token, strconv.FormatInt(start.Battle.ID, 10))
	if err != nil {
		t.Fatalf("secondary browser: %v\n%s", err, output)
	}
	t.Log(string(output))
}
