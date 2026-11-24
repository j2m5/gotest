package db_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/middleware"
)

func TestAccountAchievementsHTTPHistoricalAccountRead(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	token := strings.Repeat("a", 64)
	if err := createStoredSession(t, s, ctx, 1, auth.TokenDigest(token), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	cookie := &http.Cookie{Name: middleware.SessionCookie, Value: token}
	read := func() []map[string]any {
		t.Helper()
		w := flowRequest(t, h, "GET", "/api/account/achievements?user_id=2&character_id=3", "", cookie, 200)
		var body map[string][]map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body) != 1 || body["achievements"] == nil {
			t.Fatalf("expected non-null achievements: %s", w.Body)
		}
		return body["achievements"]
	}
	if got := read(); len(got) != 0 {
		t.Fatalf("empty account: %+v", got)
	}
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "profile-start")
	mustExec(t, ctx, s, `UPDATE achievements SET name='Edited title' WHERE code=$1`, capitalAchievementCode)
	assertCapitalAchievementWin(t, f, "profile-win", true)
	var earned time.Time
	if err := s.pool.QueryRow(ctx, `SELECT created_at FROM user_achievements WHERE user_id=1`).Scan(&earned); err != nil {
		t.Fatal(err)
	}
	first := read()
	if len(first) != 1 || len(first[0]) != 3 || first[0]["code"] != capitalAchievementCode || first[0]["name"] != "Защитник столицы" {
		t.Fatalf("historical achievement: %+v", first)
	}
	date, err := time.Parse(time.RFC3339Nano, first[0]["earned_at"].(string))
	if err != nil || !date.Equal(earned) {
		t.Fatalf("receipt date: %v %v; want %v", date, err, earned)
	}
	for _, selection := range []string{"1", "2", "NULL"} {
		mustExec(t, ctx, s, `UPDATE users SET character_id=`+selection+` WHERE id=1`)
		if got := read(); !reflect.DeepEqual(got, first) {
			t.Fatalf("selection changed account achievements: %+v", got)
		}
	}
	// A second, independent real reward verifies newest-first ordering. Only this
	// disposable fixture's catalog changes; receipt and plan guards stay enabled.
	mustExec(t, ctx, s, `INSERT INTO achievements(code,name,cartel_coins) VALUES('profile_second','Second title',1)`)
	mustExec(t, ctx, s, `UPDATE location_npcs SET victory_achievement_id=(SELECT id FROM achievements WHERE code='profile_second')
		WHERE victory_achievement_id IS NOT NULL`)
	g := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[1], "profile-second-start")
	if result, err := g.cast("profile-second-win"); err != nil || result.Battle.Status != combat.Won {
		t.Fatalf("second achievement win: %+v %v", result, err)
	}
	if got := read(); len(got) != 2 || got[0]["code"] != "profile_second" || !reflect.DeepEqual(got[1], first[0]) {
		t.Fatalf("newest achievement first: %+v", got)
	}
	otherToken := strings.Repeat("b", 64)
	if err := createStoredSession(t, s, ctx, 2, auth.TokenDigest(otherToken), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	w := flowRequest(t, h, "GET", "/api/account/achievements?user_id=1&character_id=1", "", &http.Cookie{Name: middleware.SessionCookie, Value: otherToken}, 200)
	if strings.TrimSpace(w.Body.String()) != `{"achievements":[]}` {
		t.Fatalf("other account: %s", w.Body)
	}
}

func TestAccountAchievementsHTTPAccess(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	h, _ := characterFlowRouter(t, s, &flowMail{})
	const url = "/api/account/achievements"
	flowRequest(t, h, "GET", url, "", nil, 401)
	token := strings.Repeat("b", 64)
	if err := createStoredSession(t, s, ctx, 2, auth.TokenDigest(token), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	cookie := &http.Cookie{Name: middleware.SessionCookie, Value: token}
	flowRequest(t, h, "GET", url, "", cookie, 200)
	flowRequest(t, h, "POST", url, "{}", cookie, 405)
	for _, account := range []struct {
		id     string
		status int
	}{{"2", 200}, {"1", 409}, {"invalid", 400}} {
		r := httptest.NewRequest("GET", url, nil)
		r.AddCookie(cookie)
		r.Header.Set("X-Account-ID", account.id)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != account.status {
			t.Fatalf("account header %q: %d %s", account.id, w.Code, w.Body)
		}
	}
	mustExec(t, ctx, s, `UPDATE sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE user_id=2`)
	flowRequest(t, h, "GET", url, "", cookie, 401)
	mustExec(t, ctx, s, `UPDATE sessions SET expires_at=clock_timestamp()+interval '1 hour' WHERE user_id=2; UPDATE users SET email_verified_at=NULL WHERE id=2`)
	flowRequest(t, h, "GET", url, "", cookie, 401)
	mustExec(t, ctx, s, `UPDATE users SET email_verified_at=clock_timestamp() WHERE id=2;
		INSERT INTO user_bans(user_id,scope,reason,created_by_user_id) VALUES(2,'account','Restriction',1)`)
	flowRequest(t, h, "GET", url, "", cookie, 401)
	mustExec(t, ctx, s, `DELETE FROM user_bans WHERE user_id=2; DELETE FROM sessions WHERE user_id=2`)
	flowRequest(t, h, "GET", url, "", cookie, 401)
}

func TestAccountAchievementsRepositoryRechecksActor(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	r := db.NewCharacterRepository(s.pool)
	actor := repositoryActor(t, ctx, s, 2, "achievements-session")
	if _, err := r.AccountAchievements(ctx, actor); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AccountAchievements(ctx, character.Actor{UserID: 1, SessionHash: actor.SessionHash}); !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("forged actor: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := r.AccountAchievements(cancelled, actor); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	mustExec(t, ctx, s, `INSERT INTO user_bans(user_id,scope,reason,created_by_user_id) VALUES(2,'account','Restriction',1)`)
	if _, err := r.AccountAchievements(ctx, actor); !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("banned actor: %v", err)
	}
	mustExec(t, ctx, s, `DELETE FROM user_bans WHERE user_id=2; DELETE FROM sessions WHERE user_id=2`)
	if _, err := r.AccountAchievements(ctx, actor); !errors.Is(err, character.ErrUnauthenticated) {
		t.Fatalf("revoked session: %v", err)
	}
}
