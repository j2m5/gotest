package routes_test

import (
	"context"
	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/outpost"
	"gotest/internal/world"
	"net/http"
	"testing"
)

type outpostStub struct {
	empty bool
	err   error
}

func (s *outpostStub) List(_ context.Context, _ character.Actor, _, planetID int) (*outpost.Catalog, error) {
	result := &outpost.Catalog{PlanetID: planetID, Outposts: []outpost.Outpost{}}
	if !s.empty {
		result.Outposts = []outpost.Outpost{
			{ID: 5, LocationID: 7, Name: "Пост охраны", Difficulty: "easy", HP: 42, MaxHP: 60, GuardsLeft: 1, GuardCount: 2, CaptureExperience: 15, CaptureCredits: 5, CanAttack: true, AssaultKey: "order:1/1"},
			{ID: 6, LocationID: 8, Name: "Укрепление", Difficulty: "hard", Owner: &world.Faction{ID: 103, Code: "galactic_republic", Name: "Республика"}, HP: 220, MaxHP: 220, GuardsLeft: 5, GuardCount: 5, CaptureExperience: 55, CaptureCredits: 18},
		}
	}
	return result, s.err
}

func (s *outpostStub) Strike(_ context.Context, _ character.Actor, _ outpost.StrikeInput) (*outpost.StrikeResult, error) {
	return &outpost.StrikeResult{Damage: 8, ReturnDamage: 3, HP: 0, Captured: true, Replayed: s.empty, Character: (&contractCharacters{}).sample()}, s.err
}

func TestOutpostHTTPGuardsAndErrors(t *testing.T) {
	body := `{"character_id":10,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`
	for _, tc := range []contractCase{
		{method: "GET", path: "/api/world/outposts?character_id=10&planet_id=1", status: 200},
		{method: "POST", path: "/api/world/outposts/strike", body: body, status: 200},
		{method: "GET", path: "/api/world/outposts?character_id=10", status: 400},
		{method: "GET", path: "/api/world/outposts?character_id=2147483648&planet_id=1", status: 400},
		{method: "GET", path: "/api/world/outposts?character_id=10&planet_id=-1", status: 400},
		{method: "POST", path: "/api/world/outposts/strike", body: `{"character_id":10,"hp":1}`, status: 400},
		{method: "POST", path: "/api/world/outposts/strike", body: body, noCookie: true, status: 401},
		{method: "POST", path: "/api/world/outposts/strike", body: body, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, headers: http.Header{"Sec-Fetch-Site": {"cross-site"}}, status: 403},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: outpost.ErrInvalidInput, status: 400},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: outpost.ErrUnavailable, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: outpost.ErrCooldown, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: character.ErrInsufficientEnergy, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: combat.ErrInBattle, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: world.ErrPositionChanged, status: 409},
		{method: "POST", path: "/api/world/outposts/strike", body: body, characterErr: world.ErrAccessDenied, status: 403},
	} {
		t.Run(tc.method+tc.path+tc.body+http.StatusText(tc.status), func(t *testing.T) {
			server := contractServer(t, tc)
			contractExchange(t, server, contractRequest(t, server, tc), tc.status)
		})
	}
}

func TestOutpostRoutesRequireAuthAndHaveUnavailableFallback(t *testing.T) {
	s := &authStub{user: &auth.Identity{ID: 1, EmailVerifiedAt: nil}}
	// Middleware checks the authenticated account, while the optional module
	// still owns stable method semantics in minimal router compositions.
	h := router(t, s, false, 30)
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/world/outposts?character_id=1&planet_id=4", ""},
		{"POST", "/api/world/outposts/strike", `{"character_id":1,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`},
	} {
		w := request(h, tc.method, tc.path, tc.body, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous %s: %d %s", tc.path, w.Code, w.Body)
		}
		w = request(h, tc.method, tc.path, tc.body, &http.Cookie{Name: "session_token", Value: "test"})
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("fallback %s: %d %s", tc.path, w.Code, w.Body)
		}
	}
}
