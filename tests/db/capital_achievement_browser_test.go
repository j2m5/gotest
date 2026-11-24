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
	"gotest/internal/db"
	"gotest/internal/middleware"
	"gotest/tests/testenv"
)

func TestCapitalAchievementBrowserFlow(t *testing.T) {
	browser := testenv.Browser(t)
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "browser-elite-achievement")
	if _, err := f.r.Retreat(ctx, f.actor, f.battle.ID, f.in.CharacterID); err != nil {
		t.Fatal(err)
	}
	// A second character can see the account receipt immediately, without
	// bypassing the defeated elite's production respawn or character cooldowns.
	g := newPlacementPatternEncounter(t, s, ctx, capitalElitePatternRoutes[1])
	if _, err := db.NewCharacterRepository(s.pool).SetActive(ctx, f.actor, &f.in.CharacterID); err != nil {
		t.Fatal(err)
	}
	locationPath := func(locationID int) string {
		var planetID int
		if err := s.pool.QueryRow(ctx, `SELECT planet_id FROM locations WHERE id=$1`, locationID).Scan(&planetID); err != nil {
			t.Fatal(err)
		}
		return "/galaxy/planets/" + strconv.Itoa(planetID) + "/locations/" + strconv.Itoa(locationID)
	}
	token := strings.Repeat("c", 64)
	repositoryActor(t, ctx, s, 1, auth.TokenDigest(token))
	handler, _ := characterFlowRouter(t, s, &flowMail{})
	server := httptest.NewServer(handler)
	defer server.Close()
	browserCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	output, err := runCombatBrowserDriver(browserCtx, browser, profile, filepath.Join("..", "frontend", "achievement.browser.mjs"),
		server.URL, browser, profile, middleware.SessionCookie, token, strconv.Itoa(f.abilityID),
		locationPath(f.in.LocationID), strconv.Itoa(f.in.CharacterID), strconv.Itoa(f.in.LocationID), strconv.Itoa(f.in.NPCSpawnID),
		locationPath(g.in.LocationID), strconv.Itoa(g.in.CharacterID), strconv.Itoa(g.in.LocationID), strconv.Itoa(g.in.NPCSpawnID))
	if err != nil {
		t.Fatalf("achievement browser: %v\n%s", err, output)
	}
	assertCapitalAchievementLedger(t, f, 1, 5)
}
