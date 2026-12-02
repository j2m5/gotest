package routes_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	openapirouters "github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
	"gotest/internal/ability"
	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/crafting"
	"gotest/internal/equipment"
	"gotest/internal/forum"
	"gotest/internal/handlers"
	"gotest/internal/inventory"
	"gotest/internal/merchant"
	"gotest/internal/middleware"
	"gotest/internal/npc"
	"gotest/internal/outpost"
	"gotest/internal/presence"
	"gotest/internal/realtime"
	"gotest/internal/routes"
	"gotest/internal/validation"
	"gotest/internal/wallet"
	"gotest/internal/world"
)

func loadOpenAPI(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(filepath.Join("..", "..", "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestOpenAPIDocument(t *testing.T) {
	doc := loadOpenAPI(t)
	ids := map[string]bool{}
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.OperationID == "" || ids[operation.OperationID] {
				t.Fatalf("%s %s: missing or duplicate operationId", method, path)
			}
			ids[operation.OperationID] = true
		}
	}
	if len(ids) == 0 {
		t.Fatal("the API document has no operations")
	}
}

// Reuse the route suite's service doubles, with populated collections so that
// array item schemas and both null/non-null DTO variants are actually exercised.
type contractCharacters struct {
	characterStub
	empty, populated bool
}

func (s *contractCharacters) sample() *character.Character {
	c := &character.Character{ID: 10, Name: "Malgus", FactionID: 2, ClassID: 8,
		LocationID: 1,
		Role:       "damage", Level: 1, Experience: 0, HP: 100, HPCurrent: 100, MP: 50, MPCurrent: 50}
	c.Regeneration = character.Regeneration{
		HPBaseline: c.HPCurrent, MPBaseline: c.MPCurrent,
		HPUpdatedAt: time.Now(), MPUpdatedAt: time.Now(), ObservedAt: time.Now(),
		HPFullRestoreMS: character.HealthRecoveryPeriod.Milliseconds(), MPFullRestoreMS: character.EnergyRecoveryPeriod.Milliseconds(),
	}
	if s.populated {
		c.Avatar = new("/avatars/sith.png")
	}
	return c
}

func (s *contractCharacters) List(context.Context, character.Actor) (*character.Roster, error) {
	roster := &character.Roster{Characters: []character.Character{}}
	if !s.empty {
		roster.Characters = append(roster.Characters, *s.sample())
		roster.ActiveCharacterID = new(10)
	}
	return roster, s.err
}

func (s *contractCharacters) Profile(context.Context, character.Actor, int) (*character.PublicProfile, error) {
	c := s.sample()
	return &character.PublicProfile{ID: c.ID, Name: c.Name, FactionID: c.FactionID, ClassID: c.ClassID,
		Level: c.Level, Avatar: c.Avatar, AccountRole: "moderator"}, s.err
}

func (s *contractCharacters) AccountAchievements(ctx context.Context, actor character.Actor) (*character.AccountAchievements, error) {
	result, err := s.characterStub.AccountAchievements(ctx, actor)
	if !s.empty && err == nil {
		result.Achievements = append(result.Achievements, character.AccountAchievement{
			Code: "capital_elite_victory", Name: "Защитник столицы", EarnedAt: time.Date(2026, 11, 24, 14, 0, 0, 0, time.UTC),
		})
	}
	return result, err
}

func (s *contractCharacters) Catalog(ctx context.Context) (*character.Catalog, error) {
	catalog, err := s.characterStub.Catalog(ctx)
	if s.populated {
		catalog.Factions[0].Description, catalog.Factions[0].Icon = new("Empire"), new("empire.png")
		catalog.Classes[0].Description, catalog.Classes[0].Icon = new("Sith"), new("sith.png")
	}
	return catalog, err
}

func (s *contractCharacters) Create(context.Context, character.Actor, character.CreateInput) (*character.Character, error) {
	return s.sample(), s.err
}

func (s *contractCharacters) SetActive(_ context.Context, _ character.Actor, id *int) (*character.Character, error) {
	if id == nil {
		return nil, s.err
	}
	return s.sample(), s.err
}

type contractCase struct {
	name, method, path, body string
	status                   int
	authErr, characterErr    error
	noCookie, empty, filled  bool
	invalidRequest           bool
	headers                  http.Header
	notReady, limited        bool
}

func contractServer(t *testing.T, tc contractCase) *httptest.Server {
	t.Helper()
	identity := &auth.Identity{ID: 1, Email: "p@example.test", Login: "player"}
	if tc.filled {
		identity.CharacterID = new(10)
	}
	a := &authStub{user: identity, err: tc.authErr}
	lifecycle, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	hub := realtime.New(lifecycle, a, "http://localhost:5173")
	combatHub := realtime.NewCharacterHub(lifecycle, a, "http://localhost:5173")
	c := &contractCharacters{characterStub: characterStub{err: tc.characterErr}, empty: tc.empty, populated: tc.filled}
	limit := 1000
	if tc.limited {
		limit = 1
	}
	h, err := routes.New(handlers.NewHandler(a, true, a), handlers.NewCharacterHandler(c), middleware.NewMiddleware(a), routes.Options{
		StaticDir: t.TempDir(), AuthLimit: limit, TrustedOrigin: "http://localhost:5173",
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Social: handlers.NewSocialHandler(&socialStub{filled: tc.filled}, hub.Notify), ChatEvents: hub.ServeHTTP, Lifecycle: lifecycle,
		Forum:        handlers.NewForumHandler(forum.NewService(&forumStub{filled: tc.filled})),
		Presence:     handlers.NewPresenceHandler(presence.NewService(&presenceStub{filled: tc.filled, err: tc.characterErr})),
		World:        handlers.NewWorldHandler(world.NewService(&worldStub{empty: tc.empty, err: tc.characterErr})),
		Outposts:     handlers.NewOutpostHandler(&outpostStub{empty: tc.empty, err: tc.characterErr}),
		Crafting:     handlers.NewCraftingHandler(&craftingStub{err: tc.characterErr}),
		NPC:          handlers.NewNPCHandler(npc.NewService(&npcStub{empty: tc.empty, err: tc.characterErr})),
		Wallet:       handlers.NewWalletHandler(wallet.NewService(&walletStub{empty: tc.empty, err: tc.characterErr})),
		Merchant:     handlers.NewMerchantHandler(merchant.NewService(&merchantStub{empty: tc.empty, err: tc.characterErr})),
		Inventory:    handlers.NewInventoryHandler(inventory.NewService(&inventoryStub{empty: tc.empty, err: tc.characterErr})),
		Equipment:    handlers.NewEquipmentHandler(equipment.NewService(&equipmentStub{empty: tc.empty, err: tc.characterErr})),
		Abilities:    handlers.NewAbilityHandler(ability.NewService(&abilityStub{empty: tc.empty, filled: tc.filled, err: tc.characterErr})),
		Combat:       handlers.NewCombatHandler(combat.NewService(&combatStub{empty: tc.empty, err: tc.characterErr})),
		CombatEvents: combatHub.ServeHTTP,
		Ready: func(context.Context) error {
			if tc.notReady {
				return errors.New("database offline")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(h)
	s.Client().Timeout = 5 * time.Second
	t.Cleanup(s.Close)
	return s
}

func contractRequest(t *testing.T, server *httptest.Server, tc contractCase) *http.Request {
	t.Helper()
	r, err := http.NewRequest(tc.method, server.URL+tc.path, strings.NewReader(tc.body))
	if err != nil {
		t.Fatal(err)
	}
	if tc.body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if !tc.noCookie {
		r.AddCookie(characterCookie())
	}
	for name, values := range tc.headers {
		r.Header.Del(name)
		for _, value := range values {
			r.Header.Add(name, value)
		}
	}
	return r
}

func contractOptions() *openapi3filter.Options {
	return &openapi3filter.Options{
		IncludeResponseStatus: true, RejectWhenRequestBodyNotSpecified: true,
		// Authentication itself is exercised by the real middleware. Here enforce
		// that cases using a secured operation supply its documented credential.
		AuthenticationFunc: func(_ context.Context, input *openapi3filter.AuthenticationInput) error {
			cookie, err := input.RequestValidationInput.Request.Cookie(input.SecurityScheme.Name)
			if err != nil || cookie.Value == "" {
				return errors.New("missing session cookie")
			}
			return nil
		},
	}
}

func contractInput(t *testing.T, router openapirouters.Router, r *http.Request) *openapi3filter.RequestValidationInput {
	t.Helper()
	// The document uses a same-origin server URL ("/"). The legacy matcher
	// expects an origin-relative request URL for that server, not httptest's host.
	match := r.Clone(r.Context())
	match.URL.Scheme, match.URL.Host = "", ""
	route, params, err := router.FindRoute(match)
	if err != nil {
		t.Fatal(err)
	}
	return &openapi3filter.RequestValidationInput{Request: r, Route: route, PathParams: params, Options: contractOptions()}
}

func validateContractResponse(input *openapi3filter.RequestValidationInput, status int, header http.Header, body []byte) error {
	response := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: input, Status: status, Header: header, Options: contractOptions(),
	}
	response.SetBodyBytes(body)
	return openapi3filter.ValidateResponse(context.Background(), response)
}

func contractExchange(t *testing.T, server *httptest.Server, r *http.Request, status int) (*http.Response, []byte) {
	t.Helper()
	response, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status {
		t.Fatalf("status %d, want %d: %s", response.StatusCode, status, body)
	}
	if r.Method == http.MethodHead && len(body) != 0 {
		t.Fatal("HEAD response must not have a body")
	}
	return response, body
}

func TestOpenAPIOperations(t *testing.T) {
	doc := loadOpenAPI(t)
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("a", 64)
	cases := []contractCase{
		{name: "register", method: "POST", path: "/api/auth/register", body: `{"email":"p@example.test","login":"player","password":"password"}`, status: 201},
		{name: "login session", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"password"}`, status: 200},
		{name: "login remembered", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"password","remember_me":true}`, status: 200},
		{name: "login null remember", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"password","remember_me":null}`, status: 200},
		{name: "logout", method: "POST", path: "/api/auth/logout", status: 200},
		{name: "logout no cookie", method: "POST", path: "/api/auth/logout", noCookie: true, status: 200},
		{name: "current account", method: "GET", path: "/api/auth/me", status: 200},
		{name: "current account selected", method: "GET", path: "/api/auth/me", filled: true, status: 200},
		{name: "verify JSON", method: "POST", path: "/api/auth/verify", body: `{"token":"` + token + `"}`, status: 200},
		{name: "verify query", method: "POST", path: "/api/auth/verify?token=" + token, status: 200},
		{name: "resend verification", method: "POST", path: "/api/auth/resend-verification", body: `{"email":"p@example.test","password":"password"}`, status: 200},
		{name: "forgot password", method: "POST", path: "/api/auth/forgot-password", body: `{"email":"p@example.test"}`, status: 200},
		{name: "reset password", method: "POST", path: "/api/auth/reset-password", body: `{"token":"` + token + `","password":"password"}`, status: 200},
		{name: "empty roster", method: "GET", path: "/api/characters", empty: true, status: 200},
		{name: "crafting workshop", method: "GET", path: "/api/crafting?character_id=10", status: 200},
		{name: "older crafting history", method: "GET", path: "/api/crafting?character_id=10&before=11", status: 200},
		{name: "crafting trainer", method: "POST", path: "/api/crafting/train", body: `{"character_id":10,"kind":"profession","target_id":1,"expected_price":5,"request_id":"train-1"}`, status: 200},
		{name: "crafting mission", method: "POST", path: "/api/crafting/start", body: `{"character_id":10,"kind":"mission","target_id":1,"expected_price":5,"request_id":"mission-1"}`, status: 200},
		{name: "presence count only", method: "GET", path: "/api/presence", status: 200},
		{name: "presence statuses", method: "GET", path: "/api/presence?character_ids=10,11,10", filled: true, status: 200},
		{name: "online directory empty", method: "GET", path: "/api/presence/online", status: 200},
		{name: "online directory paginated", method: "GET", path: "/api/presence/online?after_id=1", filled: true, status: 200},
		{name: "presence activity", method: "POST", path: "/api/presence/heartbeat", body: `{"character_id":10}`, status: 200},
		{name: "presence no selection", method: "POST", path: "/api/presence/heartbeat", body: `{"character_id":null}`, status: 200},
		{name: "roster null avatar", method: "GET", path: "/api/characters", status: 200},
		{name: "roster with avatar", method: "GET", path: "/api/characters", filled: true, status: 200},
		{name: "catalog null fields", method: "GET", path: "/api/characters/catalog", status: 200},
		{name: "world core neutral and captured planets", method: "GET", path: "/api/world/planets", status: 200},
		{name: "world empty catalog", method: "GET", path: "/api/world/planets", empty: true, status: 200},
		{name: "world navigation", method: "GET", path: "/api/world/navigation?character_id=10", status: 200},
		{name: "world navigation without an order", method: "GET", path: "/api/world/navigation?character_id=10", empty: true, status: 200},
		{name: "world travel", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, status: 200},
		{name: "world locations", method: "GET", path: "/api/world/locations?character_id=10&planet_id=1", status: 200},
		{name: "world outposts neutral and owned", method: "GET", path: "/api/world/outposts?character_id=10&planet_id=1", status: 200},
		{name: "world outposts empty", method: "GET", path: "/api/world/outposts?character_id=10&planet_id=1", empty: true, status: 200},
		{name: "strike captured outpost", method: "POST", path: "/api/world/outposts/strike", body: `{"character_id":10,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`, status: 200},
		{name: "strike receipt replay", method: "POST", path: "/api/world/outposts/strike", body: `{"character_id":10,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`, empty: true, status: 200},
		{name: "NPC instances", method: "GET", path: "/api/npcs?character_id=10&location_id=7", status: 200},
		{name: "learned abilities", method: "GET", path: "/api/abilities?character_id=10", status: 200},
		{name: "abilities on cooldown", method: "GET", path: "/api/abilities?character_id=10", filled: true, status: 200},
		{name: "empty abilities", method: "GET", path: "/api/abilities?character_id=10", empty: true, status: 200},
		{name: "current battle bigint string", method: "GET", path: "/api/battles/current?character_id=10", status: 200},
		{name: "no current battle", method: "GET", path: "/api/battles/current?character_id=10", empty: true, status: 200},
		{name: "start battle", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1"}`, status: 200},
		{name: "use battle ability", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, status: 200},
		{name: "replayed winning ability", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, empty: true, status: 200},
		{name: "retreat battle", method: "POST", path: "/api/battles/retreat", body: `{"battle_id":"9007199254740993","character_id":10}`, status: 200},
		{name: "battle events with cursor", method: "GET", path: "/api/battles/detail?battle_id=9007199254740993&character_id=10&after_sequence=1", status: 200},
		{name: "ended battle empty page", method: "GET", path: "/api/battles/detail?battle_id=9007199254740993&character_id=10", empty: true, status: 200},
		{name: "equipment slots and totals", method: "GET", path: "/api/equipment?character_id=10", status: 200},
		{name: "equipment empty slots", method: "GET", path: "/api/equipment?character_id=10", empty: true, status: 200},
		{name: "equipment equip exact id", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"9007199254740994","expected_revision":"9223372036854775807"}`, status: 200},
		{name: "equipment remove", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":null,"expected_revision":"0"}`, empty: true, status: 200},
		{name: "merchant class offers", method: "GET", path: "/api/merchant?character_id=10", status: 200},
		{name: "merchant empty catalog", method: "GET", path: "/api/merchant?character_id=10", empty: true, status: 200},
		{name: "merchant sale receipt exact integers", method: "POST", path: "/api/merchant/sell", body: saleBody, status: 200},
		{name: "merchant purchase receipt exact integers", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"purchase:test"}`, status: 200},
		{name: "inventory populated", method: "GET", path: "/api/inventory?character_id=10&before=9007199254740995", status: 200},
		{name: "inventory empty", method: "GET", path: "/api/inventory?character_id=10", empty: true, status: 200},
		{name: "wallet exact bigint balances", method: "GET", path: "/api/wallet?character_id=10", status: 200},
		{name: "wallet history strings and cursor", method: "GET", path: "/api/wallet/history?character_id=10&before=9007199254740994", status: 200},
		{name: "wallet empty history", method: "GET", path: "/api/wallet/history?character_id=10", empty: true, status: 200},
		{name: "empty NPC pool", method: "GET", path: "/api/npcs?character_id=10&location_id=7", empty: true, status: 200},
		{name: "world move", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8}`, status: 200},
		{name: "catalog filled fields", method: "GET", path: "/api/characters/catalog", filled: true, status: 200},
		{name: "earned account achievement with date", method: "GET", path: "/api/account/achievements", status: 200},
		{name: "empty account achievements", method: "GET", path: "/api/account/achievements", empty: true, status: 200},
		{name: "public character profile null avatar", method: "GET", path: "/api/characters/profile?character_id=10", status: 200},
		{name: "public character profile with avatar", method: "GET", path: "/api/characters/profile?character_id=10", filled: true, status: 200},
		{name: "create character", method: "POST", path: "/api/characters", body: `{"name":"Malgus","faction_id":2,"class_id":8}`, status: 201},
		{name: "select character", method: "PUT", path: "/api/characters/active", body: `{"character_id":10}`, status: 200},
		{name: "clear character", method: "PUT", path: "/api/characters/active", body: `{"character_id":null}`, status: 200},
		{name: "chat empty", method: "GET", path: "/api/chat/messages", status: 200},
		{name: "moderators empty", method: "GET", path: "/api/chat/moderators", status: 200},
		{name: "moderators selected and unselected characters", method: "GET", path: "/api/chat/moderators", filled: true, status: 200},
		{name: "chat messages and ban", method: "GET", path: "/api/chat/messages?before_id=50", filled: true, status: 200},
		{name: "chat send", method: "POST", path: "/api/chat/messages", body: `{"body":"Hello","character_id":3}`, status: 201},
		{name: "chat delete", method: "POST", path: "/api/chat/delete", body: `{"message_id":1,"reason":"Spam"}`, status: 200},
		{name: "bans", method: "GET", path: "/api/moderation/bans?user_id=2", filled: true, status: 200},
		{name: "ban", method: "POST", path: "/api/moderation/bans", body: `{"user_id":2,"scope":"account","duration_hours":null,"reason":"Spam"}`, status: 201},
		{name: "revoke ban", method: "POST", path: "/api/moderation/revoke", body: `{"ban_id":1,"reason":"Appeal"}`, status: 200},
		{name: "moderation journal", method: "GET", path: "/api/moderation/actions", filled: true, status: 200},
		{name: "chat events", method: "GET", path: "/api/chat/events?account_id=1", status: 101},
		{name: "combat events", method: "GET", path: "/api/battles/events?account_id=1&character_id=10", filled: true, status: 101},
		{name: "forum categories", method: "GET", path: "/api/forum/categories", status: 200},
		{name: "forum empty category", method: "GET", path: "/api/forum/topics?category_id=2", status: 200},
		{name: "forum topics and ban", method: "GET", path: "/api/forum/topics?category_id=2&cursor=p:5&include_hidden=true", filled: true, status: 200},
		{name: "forum opening post", method: "GET", path: "/api/forum/topic?topic_id=1", status: 200},
		{name: "forum replies hidden and visible", method: "GET", path: "/api/forum/topic?topic_id=1&after_id=1", filled: true, status: 200},
		{name: "forum create topic", method: "POST", path: "/api/forum/topics", body: `{"category_id":2,"character_id":3,"title":"Topic","body":"Opening"}`, status: 201},
		{name: "forum reply", method: "POST", path: "/api/forum/replies", body: `{"topic_id":1,"character_id":3,"body":"Reply"}`, status: 201},
		{name: "forum edit topic", method: "POST", path: "/api/forum/edit-topic", body: `{"topic_id":1,"character_id":3,"title":"Edited","body":"Updated","version":1}`, status: 200},
		{name: "forum edit reply", method: "POST", path: "/api/forum/edit-reply", body: `{"post_id":2,"character_id":3,"body":"Updated","version":1}`, status: 200},
		{name: "forum moderate", method: "POST", path: "/api/forum/moderate", body: `{"target":"topic","target_id":1,"action":"close","reason":"Resolved"}`, status: 200},
		{name: "health", method: "GET", path: "/healthz", status: 200},
		{name: "health HEAD", method: "HEAD", path: "/healthz", status: 200},
		{name: "ready", method: "GET", path: "/readyz", status: 200},
		{name: "ready HEAD", method: "HEAD", path: "/readyz", status: 200},
	}
	covered := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := contractServer(t, tc)
			r := contractRequest(t, server, tc)
			input := contractInput(t, router, r)
			if err := openapi3filter.ValidateRequest(context.Background(), input); err != nil {
				t.Fatalf("request: %v", err)
			}
			var response *http.Response
			var body []byte
			if tc.status == 101 {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				r.Header.Set("Origin", server.URL)
				c, upgrade, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(r.URL.String(), "http"), &websocket.DialOptions{HTTPHeader: r.Header})
				if err != nil {
					t.Fatal(err)
				}
				defer c.CloseNow()
				_, data, err := c.Read(ctx)
				if err != nil || string(data) != `{"type":"changed"}` {
					t.Fatalf("socket event: %s %v", data, err)
				}
				response = upgrade
			} else {
				response, body = contractExchange(t, server, r, tc.status)
			}
			if err := validateContractResponse(input, response.StatusCode, response.Header, body); err != nil {
				t.Fatalf("response: %v", err)
			}
			covered[input.Route.Operation.OperationID] = true
			if tc.path == "/api/auth/login" || tc.path == "/api/auth/logout" || tc.path == "/api/auth/reset-password" {
				cookies := response.Cookies()
				if len(cookies) != 1 || cookies[0].Name != middleware.SessionCookie || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].Path != "/" || cookies[0].SameSite != http.SameSiteLaxMode {
					t.Fatal("invalid session cookie attributes")
				}
				cookie := cookies[0]
				switch {
				case tc.name == "login remembered":
					if cookie.MaxAge <= 0 || cookie.Expires.IsZero() {
						t.Fatal("missing persistent expiry")
					}
				case tc.path == "/api/auth/login":
					if cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
						t.Fatal("ordinary cookie must not persist")
					}
				default:
					if cookie.Value != "" || cookie.MaxAge != -1 {
						t.Fatal("cookie must be expired")
					}
				}
			}
		})
	}
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			if !covered[operation.OperationID] {
				t.Errorf("%s %s needs a successful HTTP contract scenario", method, path)
			}
		}
	}
}

func TestOpenAPIErrorResponses(t *testing.T) {
	doc := loadOpenAPI(t)
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	credentials := `{"email":"p@example.test","password":"password"}`
	registration := `{"email":"p@example.test","login":"player","password":"password"}`
	token := strings.Repeat("a", 64)
	reset := `{"token":"` + token + `","password":"password"}`
	create := `{"name":"Malgus","faction_id":2,"class_id":8}`
	invalid := &validation.Error{Fields: validation.Fields{"email": {"Invalid email"}}}
	failure := errors.New("internal detail")
	cases := []contractCase{
		{name: "register conflict", method: "POST", path: "/api/auth/register", body: registration, authErr: auth.ErrConflict, status: 409},
		{name: "invalid crafting cursor", method: "GET", path: "/api/crafting?character_id=10&before=zero", invalidRequest: true, status: 400},
		{name: "crafting character missing", method: "GET", path: "/api/crafting", invalidRequest: true, status: 400},
		{name: "malformed craft training", method: "POST", path: "/api/crafting/train", body: "{", invalidRequest: true, status: 400},
		{name: "crafting slots full", method: "POST", path: "/api/crafting/train", body: `{"character_id":10,"kind":"profession","target_id":1,"expected_price":5,"request_id":"trainer"}`, characterErr: crafting.ErrSlots, status: 409},
		{name: "crafting materials insufficient", method: "POST", path: "/api/crafting/start", body: `{"character_id":10,"kind":"craft","target_id":1,"item_template_id":5,"expected_price":0,"request_id":"make"}`, characterErr: crafting.ErrMaterials, status: 409},
		{name: "noncanonical crafting cursor", method: "GET", path: "/api/crafting?character_id=10&before=01", invalidRequest: true, status: 400},
		{name: "missing confirmed craft price", method: "POST", path: "/api/crafting/start", body: `{"character_id":10,"kind":"craft","target_id":1,"item_template_id":5,"request_id":"make"}`, invalidRequest: true, status: 400},
		{name: "presence unauthenticated", method: "GET", path: "/api/presence", noCookie: true, invalidRequest: true, status: 401},
		{name: "world unauthenticated", method: "GET", path: "/api/world/planets", noCookie: true, invalidRequest: true, status: 401},
		{name: "world wrong account", method: "GET", path: "/api/world/planets", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "world revoked session", method: "GET", path: "/api/world/planets", authErr: auth.ErrUnauthenticated, status: 401},
		{name: "world storage failure", method: "GET", path: "/api/world/planets", characterErr: failure, status: 500},
		{name: "world navigation missing character", method: "GET", path: "/api/world/navigation", invalidRequest: true, status: 400},
		{name: "world travel missing source", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1}`, invalidRequest: true, status: 400},
		{name: "world travel unknown field", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7,"faction_id":103}`, invalidRequest: true, status: 400},
		{name: "world travel account mismatch", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "world travel no cookie", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, noCookie: true, invalidRequest: true, status: 401},
		{name: "world travel stale selection", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, characterErr: world.ErrCharacterChanged, status: 409},
		{name: "world travel stale position", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, characterErr: world.ErrPositionChanged, status: 409},
		{name: "world travel denied", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, characterErr: world.ErrAccessDenied, status: 403},
		{name: "world travel during battle", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, characterErr: combat.ErrInBattle, status: 409},
		{name: "local move during battle", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":8,"from_location_id":7}`, characterErr: combat.ErrInBattle, status: 409},
		{name: "world travel missing planet", method: "POST", path: "/api/world/travel", body: `{"character_id":10,"planet_id":1,"from_location_id":7}`, characterErr: world.ErrNotFound, status: 404},
		{name: "locations missing planet", method: "GET", path: "/api/world/locations?character_id=10", invalidRequest: true, status: 400},
		{name: "outposts missing planet", method: "GET", path: "/api/world/outposts?character_id=10", invalidRequest: true, status: 400},
		{name: "outposts stale round", method: "POST", path: "/api/world/outposts/strike", body: `{"character_id":10,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`, characterErr: outpost.ErrUnavailable, status: 409},
		{name: "outposts cooldown", method: "POST", path: "/api/world/outposts/strike", body: `{"character_id":10,"outpost_id":5,"assault_key":"order:1/1","request_key":"strike:1"}`, characterErr: outpost.ErrCooldown, status: 409},
		{name: "NPC missing location", method: "GET", path: "/api/npcs?character_id=10", invalidRequest: true, status: 400},
		{name: "abilities missing character", method: "GET", path: "/api/abilities", invalidRequest: true, status: 400},
		{name: "abilities invalid character", method: "GET", path: "/api/abilities?character_id=0", invalidRequest: true, status: 400},
		{name: "abilities overflow character", method: "GET", path: "/api/abilities?character_id=2147483648", invalidRequest: true, status: 400},
		{name: "abilities no cookie", method: "GET", path: "/api/abilities?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "abilities wrong account", method: "GET", path: "/api/abilities?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "abilities stale selection", method: "GET", path: "/api/abilities?character_id=10", characterErr: character.ErrSelectionChanged, status: 409},
		{name: "abilities no selection", method: "GET", path: "/api/abilities?character_id=10", characterErr: character.ErrSelectionRequired, status: 409},
		{name: "abilities revoked session", method: "GET", path: "/api/abilities?character_id=10", characterErr: character.ErrUnauthenticated, status: 401},
		{name: "abilities storage failure", method: "GET", path: "/api/abilities?character_id=10", characterErr: failure, status: 500},
		{name: "battle missing character", method: "GET", path: "/api/battles/current", invalidRequest: true, status: 400},
		{name: "combat socket missing character", method: "GET", path: "/api/battles/events?account_id=1", headers: http.Header{"Origin": {"http://localhost:5173"}}, invalidRequest: true, status: 400},
		{name: "combat socket foreign selection", method: "GET", path: "/api/battles/events?account_id=1&character_id=11", headers: http.Header{"Origin": {"http://localhost:5173"}}, filled: true, status: 409},
		{name: "combat socket untrusted origin", method: "GET", path: "/api/battles/events?account_id=1&character_id=10", headers: http.Header{"Origin": {"https://evil.example"}}, filled: true, status: 403},
		{name: "battle invalid character", method: "GET", path: "/api/battles/current?character_id=-1", invalidRequest: true, status: 400},
		{name: "battle overflow character", method: "GET", path: "/api/battles/current?character_id=2147483648", invalidRequest: true, status: 400},
		{name: "battle no cookie", method: "GET", path: "/api/battles/current?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "battle wrong account", method: "GET", path: "/api/battles/current?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "battle no selection", method: "GET", path: "/api/battles/current?character_id=10", characterErr: character.ErrSelectionRequired, status: 409},
		{name: "battle changed character", method: "GET", path: "/api/battles/current?character_id=10", characterErr: character.ErrSelectionChanged, status: 409},
		{name: "battle session revoked", method: "GET", path: "/api/battles/current?character_id=10", characterErr: character.ErrUnauthenticated, status: 401},
		{name: "battle storage failure", method: "GET", path: "/api/battles/current?character_id=10", characterErr: failure, status: 500},
		{name: "start no cookie", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1"}`, noCookie: true, invalidRequest: true, status: 401},
		{name: "start wrong account", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1"}`, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "start missing key", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4}`, invalidRequest: true, status: 400},
		{name: "start forbidden client HP", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1","hp":1}`, invalidRequest: true, status: 400},
		{name: "battle numeric bigint", method: "POST", path: "/api/battles/use", body: `{"battle_id":9007199254740993,"character_id":10,"ability_id":1,"request_key":"cast:1"}`, invalidRequest: true, status: 400},
		{name: "battle leading zero", method: "POST", path: "/api/battles/use", body: `{"battle_id":"01","character_id":10,"ability_id":1,"request_key":"cast:1"}`, invalidRequest: true, status: 400},
		{name: "battle overflow bigint", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9223372036854775808","character_id":10,"ability_id":1,"request_key":"cast:1"}`, status: 400},
		{name: "battle empty cursor", method: "GET", path: "/api/battles/detail?battle_id=1&character_id=10&after_sequence=", invalidRequest: true, status: 400},
		{name: "battle missing ID", method: "GET", path: "/api/battles/detail?character_id=10", invalidRequest: true, status: 400},
		{name: "NPC busy", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1"}`, characterErr: combat.ErrNPCUnavailable, status: 409},
		{name: "character defeated", method: "POST", path: "/api/battles/start", body: `{"character_id":10,"location_id":1,"npc_spawn_id":4,"request_key":"start:1"}`, characterErr: combat.ErrDefeated, status: 409},
		{name: "battle key conflict", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: combat.ErrConflict, status: 409},
		{name: "cast missing battle", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: combat.ErrNotFound, status: 404},
		{name: "battle finished", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: combat.ErrFinished, status: 409},
		{name: "ability unavailable", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: ability.ErrUnavailable, status: 409},
		{name: "ability cooldown", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: ability.ErrCooldown, status: 409},
		{name: "ability global cooldown", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: ability.ErrGlobalCooldown, status: 409},
		{name: "ability insufficient energy", method: "POST", path: "/api/battles/use", body: `{"battle_id":"9007199254740993","character_id":10,"ability_id":1,"request_key":"cast:1"}`, characterErr: character.ErrInsufficientEnergy, status: 409},
		{name: "retreat stale selection", method: "POST", path: "/api/battles/retreat", body: `{"battle_id":"9007199254740993","character_id":10}`, characterErr: character.ErrSelectionChanged, status: 409},
		{name: "view foreign battle", method: "GET", path: "/api/battles/detail?battle_id=1&character_id=10", characterErr: combat.ErrNotFound, status: 404},
		{name: "equipment missing character", method: "GET", path: "/api/equipment", invalidRequest: true, status: 400},
		{name: "equipment unknown slot", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"belt","item_id":null,"expected_revision":"0"}`, invalidRequest: true, status: 400},
		{name: "equipment missing item field", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","expected_revision":"0"}`, invalidRequest: true, status: 400},
		{name: "equipment noncanonical revision", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":null,"expected_revision":"00"}`, invalidRequest: true, status: 400},
		{name: "equipment missing revision", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":null}`, invalidRequest: true, status: 400},
		{name: "equipment integer item id", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":123,"expected_revision":"0"}`, invalidRequest: true, status: 400},
		{name: "equipment revision overflow", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"9223372036854775808"}`, status: 400},
		{name: "equipment no cookie", method: "GET", path: "/api/equipment?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "equipment wrong account", method: "GET", path: "/api/equipment?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "equipment conflicting revision", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"0"}`, characterErr: equipment.ErrChanged, status: 409},
		{name: "equipment level", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"0"}`, characterErr: equipment.ErrLevelRequired, status: 409},
		{name: "equipment incompatible", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"0"}`, characterErr: equipment.ErrIncompatible, status: 409},
		{name: "equipment overflow", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"0"}`, characterErr: equipment.ErrOverflow, status: 409},
		{name: "equipment missing item", method: "PUT", path: "/api/equipment", body: `{"character_id":10,"slot":"chest","item_id":"1","expected_revision":"0"}`, characterErr: equipment.ErrItemNotFound, status: 404},
		{name: "merchant missing character", method: "GET", path: "/api/merchant", invalidRequest: true, status: 400},
		{name: "inventory invalid cursor", method: "GET", path: "/api/inventory?character_id=10&before=0", invalidRequest: true, status: 400},
		{name: "inventory overflow cursor", method: "GET", path: "/api/inventory?character_id=10&before=9223372036854775808", status: 400},
		{name: "merchant wrong account", method: "GET", path: "/api/merchant?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "inventory no cookie", method: "GET", path: "/api/inventory?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "merchant changed character", method: "GET", path: "/api/merchant?character_id=10", characterErr: character.ErrSelectionChanged, status: 409},
		{name: "merchant unavailable", method: "GET", path: "/api/merchant?character_id=10", characterErr: merchant.ErrUnavailable, status: 404},
		{name: "purchase invalid price", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"01","request_id":"test"}`, invalidRequest: true, status: 400},
		{name: "purchase price overflow", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"9223372036854775808","request_id":"test"}`, status: 400},
		{name: "purchase invalid key", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"bad key"}`, invalidRequest: true, status: 400},
		{name: "purchase unknown field", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"test","user_id":2}`, invalidRequest: true, status: 400},
		{name: "purchase insufficient funds", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"test"}`, characterErr: wallet.ErrInsufficientFunds, status: 409},
		{name: "purchase changed price", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"test"}`, characterErr: merchant.ErrPriceChanged, status: 409},
		{name: "sale unavailable item", method: "POST", path: "/api/merchant/sell", body: saleBody, characterErr: merchant.ErrItemUnavailable, status: 404},
		{name: "sale equipped item", method: "POST", path: "/api/merchant/sell", body: saleBody, characterErr: merchant.ErrItemEquipped, status: 409},
		{name: "sale changed payload", method: "POST", path: "/api/merchant/sell", body: saleBody, characterErr: merchant.ErrSaleConflict, status: 409},
		{name: "purchase changed payload", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"test"}`, characterErr: merchant.ErrConflict, status: 409},
		{name: "purchase foreign offer", method: "POST", path: "/api/merchant/purchase", body: `{"character_id":10,"offer_id":1,"expected_price":"30","request_id":"test"}`, characterErr: merchant.ErrOfferUnavailable, status: 404},
		{name: "wallet missing character", method: "GET", path: "/api/wallet", invalidRequest: true, status: 400},
		{name: "wallet invalid character", method: "GET", path: "/api/wallet?character_id=2147483648", invalidRequest: true, status: 400},
		{name: "wallet invalid cursor", method: "GET", path: "/api/wallet/history?character_id=10&before=0", invalidRequest: true, status: 400},
		{name: "wallet overflow cursor", method: "GET", path: "/api/wallet/history?character_id=10&before=9223372036854775808", status: 400},
		{name: "wallet empty cursor", method: "GET", path: "/api/wallet/history?character_id=10&before=", invalidRequest: true, status: 400},
		{name: "wallet no cookie", method: "GET", path: "/api/wallet?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "wallet wrong account", method: "GET", path: "/api/wallet?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "wallet changed character", method: "GET", path: "/api/wallet?character_id=10", characterErr: character.ErrSelectionChanged, status: 409},
		{name: "wallet no character", method: "GET", path: "/api/wallet/history?character_id=10", characterErr: character.ErrSelectionRequired, status: 409},
		{name: "wallet storage failure", method: "GET", path: "/api/wallet/history?character_id=10", characterErr: failure, status: 500},
		{name: "NPC invalid character", method: "GET", path: "/api/npcs?character_id=0&location_id=7", invalidRequest: true, status: 400},
		{name: "NPC no cookie", method: "GET", path: "/api/npcs?character_id=10&location_id=7", noCookie: true, invalidRequest: true, status: 401},
		{name: "NPC wrong account", method: "GET", path: "/api/npcs?character_id=10&location_id=7", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "NPC stale position", method: "GET", path: "/api/npcs?character_id=10&location_id=7", characterErr: world.ErrPositionChanged, status: 409},
		{name: "NPC lost world", method: "GET", path: "/api/npcs?character_id=10&location_id=7", characterErr: world.ErrAccessDenied, status: 403},
		{name: "NPC storage failure", method: "GET", path: "/api/npcs?character_id=10&location_id=7", characterErr: failure, status: 500},
		{name: "locations wrong planet", method: "GET", path: "/api/world/locations?character_id=10&planet_id=2", characterErr: world.ErrWrongPlanet, status: 409},
		{name: "move missing source", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7}`, invalidRequest: true, status: 400},
		{name: "move unknown field", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8,"planet_id":1}`, invalidRequest: true, status: 400},
		{name: "move missing location", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8}`, characterErr: world.ErrLocationNotFound, status: 404},
		{name: "move stale position", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8}`, characterErr: world.ErrPositionChanged, status: 409},
		{name: "move wrong account", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8}`, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "move no cookie", method: "POST", path: "/api/world/move", body: `{"character_id":10,"location_id":7,"from_location_id":8}`, noCookie: true, invalidRequest: true, status: 401},
		{name: "presence wrong account", method: "GET", path: "/api/presence", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "presence malformed IDs", method: "GET", path: "/api/presence?character_ids=0", status: 400},
		{name: "presence missing selection key", method: "POST", path: "/api/presence/heartbeat", body: `{}`, invalidRequest: true, status: 400},
		{name: "presence stale selection", method: "POST", path: "/api/presence/heartbeat", body: `{"character_id":10}`, characterErr: presence.ErrCharacterChanged, status: 409},
		{name: "presence storage failure", method: "GET", path: "/api/presence/online", characterErr: failure, status: 500},
		{name: "register invalid", method: "POST", path: "/api/auth/register", body: registration, authErr: invalid, status: 422},
		{name: "register internal", method: "POST", path: "/api/auth/register", body: registration, authErr: failure, status: 500},
		{name: "wrong credentials", method: "POST", path: "/api/auth/login", body: credentials, authErr: auth.ErrInvalidCredentials, status: 401},
		{name: "unverified", method: "POST", path: "/api/auth/login", body: credentials, authErr: auth.ErrUnverified, status: 403},
		{name: "login internal", method: "POST", path: "/api/auth/login", body: credentials, authErr: failure, status: 500},
		{name: "logout internal", method: "POST", path: "/api/auth/logout", authErr: failure, status: 500},
		{name: "logout account changed", method: "POST", path: "/api/auth/logout", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "logout invalid account", method: "POST", path: "/api/auth/logout", headers: http.Header{"X-Account-ID": {"bad"}}, invalidRequest: true, status: 400},
		{name: "me account changed", method: "GET", path: "/api/auth/me", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "roster account changed", method: "GET", path: "/api/characters", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "catalog account changed", method: "GET", path: "/api/characters/catalog", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "account achievements no cookie", method: "GET", path: "/api/account/achievements", noCookie: true, invalidRequest: true, status: 401},
		{name: "account achievements wrong account", method: "GET", path: "/api/account/achievements", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "account achievements storage failure", method: "GET", path: "/api/account/achievements", characterErr: failure, status: 500},
		{name: "profile account changed", method: "GET", path: "/api/characters/profile?character_id=10", headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "profile no cookie", method: "GET", path: "/api/characters/profile?character_id=10", noCookie: true, invalidRequest: true, status: 401},
		{name: "profile missing", method: "GET", path: "/api/characters/profile?character_id=10", characterErr: character.ErrNotFound, status: 404},
		{name: "profile missing ID", method: "GET", path: "/api/characters/profile", invalidRequest: true, status: 400},
		{name: "profile malformed ID", method: "GET", path: "/api/characters/profile?character_id=abc", invalidRequest: true, status: 400},
		{name: "profile ID overflow", method: "GET", path: "/api/characters/profile?character_id=2147483648", invalidRequest: true, status: 400},
		{name: "profile internal", method: "GET", path: "/api/characters/profile?character_id=10", characterErr: failure, status: 500},
		{name: "create account changed", method: "POST", path: "/api/characters", body: create, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "selection account changed", method: "PUT", path: "/api/characters/active", body: `{"character_id":null}`, headers: http.Header{"X-Account-ID": {"2"}}, status: 409},
		{name: "me no cookie", method: "GET", path: "/api/auth/me", noCookie: true, invalidRequest: true, status: 401},
		{name: "me internal", method: "GET", path: "/api/auth/me", authErr: failure, status: 500},
		{name: "bad verification token", method: "POST", path: "/api/auth/verify", body: `{"token":"` + token + `"}`, authErr: auth.ErrInvalidToken, status: 400},
		{name: "resend bad credentials", method: "POST", path: "/api/auth/resend-verification", body: credentials, authErr: auth.ErrInvalidCredentials, status: 401},
		{name: "already verified", method: "POST", path: "/api/auth/resend-verification", body: credentials, authErr: auth.ErrAlreadyVerified, status: 409},
		{name: "outbox unavailable", method: "POST", path: "/api/auth/resend-verification", body: credentials, authErr: failure, status: 500},
		{name: "forgot invalid email", method: "POST", path: "/api/auth/forgot-password", body: `{"email":"bad"}`, authErr: invalid, status: 422},
		{name: "reset queue unavailable", method: "POST", path: "/api/auth/forgot-password", body: `{"email":"p@example.test"}`, authErr: failure, status: 503},
		{name: "bad reset token", method: "POST", path: "/api/auth/reset-password", body: reset, authErr: auth.ErrInvalidResetToken, status: 400},
		{name: "reset invalid password", method: "POST", path: "/api/auth/reset-password", body: reset, authErr: &validation.Error{Fields: validation.Fields{"password": {"Too short"}}}, status: 422},
		{name: "reset internal", method: "POST", path: "/api/auth/reset-password", body: reset, authErr: failure, status: 500},
		{name: "character missing", method: "PUT", path: "/api/characters/active", body: `{"character_id":10}`, characterErr: character.ErrNotFound, status: 404},
		{name: "name taken", method: "POST", path: "/api/characters", body: create, characterErr: character.ErrNameTaken, status: 409},
		{name: "class mismatch", method: "POST", path: "/api/characters", body: create, characterErr: character.ErrInvalidClass, status: 422},
		{name: "character validation", method: "POST", path: "/api/characters", body: create, characterErr: &validation.Error{Fields: validation.Fields{"name": {"Too short"}}}, status: 422},
		{name: "session expired in repository", method: "GET", path: "/api/characters", characterErr: character.ErrUnauthenticated, status: 401},
		{name: "character internal", method: "GET", path: "/api/characters", characterErr: failure, status: 500},
		{name: "catalog internal", method: "GET", path: "/api/characters/catalog", characterErr: failure, status: 500},
		{name: "invalid JSON", method: "POST", path: "/api/auth/login", body: `{`, invalidRequest: true, status: 400},
		{name: "unknown fields", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"password","role_id":1}`, invalidRequest: true, status: 400},
		{name: "wrong field type", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"password","remember_me":"yes"}`, invalidRequest: true, status: 400},
		{name: "missing selection", method: "PUT", path: "/api/characters/active", body: `{}`, invalidRequest: true, status: 400},
		{name: "wrong content type", method: "POST", path: "/api/auth/login", body: credentials, headers: http.Header{"Content-Type": {"text/plain"}}, invalidRequest: true, status: 415},
		{name: "body too large", method: "POST", path: "/api/auth/login", body: `{"email":"p@example.test","password":"` + strings.Repeat("a", 17<<10) + `"}`, status: 413},
		{name: "origin rejected", method: "POST", path: "/api/auth/login", body: credentials, headers: http.Header{"Sec-Fetch-Site": {"cross-site"}}, status: 403},
		{name: "rate limited", method: "POST", path: "/api/auth/login", body: credentials, limited: true, status: 429},
		{name: "not ready", method: "GET", path: "/readyz", notReady: true, status: 503},
		{name: "not ready HEAD", method: "HEAD", path: "/readyz", notReady: true, status: 503},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := contractServer(t, tc)
			r := contractRequest(t, server, tc)
			input := contractInput(t, router, r)
			err := openapi3filter.ValidateRequest(context.Background(), input)
			if (err != nil) != tc.invalidRequest {
				t.Fatalf("request validity differs from scenario (invalid=%v): %v", tc.invalidRequest, err)
			}
			// Rebuild the request: a failed decoder may have consumed its body.
			r = contractRequest(t, server, tc)
			if tc.limited {
				contractExchange(t, server, contractRequest(t, server, tc), 200)
			}
			response, body := contractExchange(t, server, r, tc.status)
			if err := validateContractResponse(input, response.StatusCode, response.Header, body); err != nil {
				t.Fatalf("response: %v", err)
			}
		})
	}
}

func TestOpenAPIRoutingErrors(t *testing.T) {
	doc := loadOpenAPI(t)
	server := contractServer(t, contractCase{})
	for path, item := range doc.Paths.Map() {
		t.Run(path, func(t *testing.T) {
			r := contractRequest(t, server, contractCase{method: "DELETE", path: path})
			response, body := contractExchange(t, server, r, 405)
			responses := openapi3.NewResponses()
			responses.Set("405", doc.Components.Responses["MethodNotAllowed"])
			input := &openapi3filter.RequestValidationInput{Request: r, Route: &openapirouters.Route{
				Spec: doc, Operation: &openapi3.Operation{Responses: responses},
			}}
			if err := validateContractResponse(input, response.StatusCode, response.Header, body); err != nil {
				t.Fatal(err)
			}
			methods := []string{}
			for method := range item.Operations() {
				methods = append(methods, method)
			}
			sort.Strings(methods)
			if allow := response.Header.Get("Allow"); allow != strings.Join(methods, ", ") {
				t.Errorf("Allow=%q differs from documented methods %v", allow, methods)
			}
		})
	}
	r := contractRequest(t, server, contractCase{method: "GET", path: "/api/not-a-route"})
	response, body := contractExchange(t, server, r, 404)
	responses := openapi3.NewResponses()
	responses.Set("404", doc.Components.Responses["NotFound"])
	input := &openapi3filter.RequestValidationInput{Request: r, Route: &openapirouters.Route{
		Spec: doc, Operation: &openapi3.Operation{Responses: responses},
	}}
	if err := validateContractResponse(input, response.StatusCode, response.Header, body); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAPIRejectsResponseDrift(t *testing.T) {
	doc := loadOpenAPI(t)
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	tc := contractCase{method: "GET", path: "/api/auth/me"}
	server := contractServer(t, tc)
	r := contractRequest(t, server, tc)
	input := contractInput(t, router, r)
	response, body := contractExchange(t, server, r, 200)
	if err := validateContractResponse(input, 200, response.Header, body); err != nil {
		t.Fatal(err)
	}
	// Start from an actual HTTP response, then introduce typical accidental DTO
	// regressions. If the harness ever skips validation these probes must fail.
	for _, change := range []string{"missing nullable field", "wrong type", "private field", "unexpected status", "missing header", "wrong content type"} {
		t.Run(change, func(t *testing.T) {
			var decoded map[string]any
			if err := json.Unmarshal(body, &decoded); err != nil {
				t.Fatal(err)
			}
			user := decoded["user"].(map[string]any)
			header, status := response.Header.Clone(), 200
			switch change {
			case "missing nullable field":
				delete(user, "character_id")
			case "wrong type":
				user["id"] = "1"
			case "private field":
				user["password_hash"] = "must-not-be-public"
			case "unexpected status":
				status = 202
			case "missing header":
				header.Del("Cache-Control")
			case "wrong content type":
				header.Set("Content-Type", "text/plain")
			default:
				t.Fatal(fmt.Sprintf("unknown mutation %q", change))
			}
			changed, err := json.Marshal(decoded)
			if err != nil {
				t.Fatal(err)
			}
			if err := validateContractResponse(input, status, header, changed); err == nil {
				t.Fatal("incompatible response was accepted")
			}
		})
	}
}
