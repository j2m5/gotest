package routes

import (
	"context"
	"gotest/internal/clientip"
	"gotest/internal/handlers"
	"gotest/internal/httpapi"
	"gotest/internal/middleware"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Options struct {
	StaticDir, TrustedOrigin string
	RequireStatic            bool
	AuthLimit                int
	TrustedProxies           clientip.Policy
	Logger                   *slog.Logger
	Ready                    func(context.Context) error
	Lifecycle                context.Context
	Social                   *handlers.SocialHandler
	Forum                    *handlers.ForumHandler
	Presence                 *handlers.PresenceHandler
	World                    *handlers.WorldHandler
	Outposts                 *handlers.OutpostHandler
	NPC                      *handlers.NPCHandler
	Wallet                   *handlers.WalletHandler
	Merchant                 *handlers.MerchantHandler
	Crafting                 *handlers.CraftingHandler
	Inventory                *handlers.InventoryHandler
	Equipment                *handlers.EquipmentHandler
	Abilities                *handlers.AbilityHandler
	Combat                   *handlers.CombatHandler
	ChatEvents               http.HandlerFunc
	CombatEvents             http.HandlerFunc
}

func New(h *handlers.Handler, characters *handlers.CharacterHandler, m *middleware.Middleware, options Options) (http.Handler, error) {
	static, err := newStaticHandler(options.StaticDir, options.RequireStatic)
	if err != nil {
		return nil, err
	}
	api := http.NewServeMux()
	limiter := middleware.NewRateLimiter(options.AuthLimit, time.Minute, options.TrustedProxies)
	bind := func(route, method string, handler http.HandlerFunc, limited bool) {
		endpoint := methodHandler(map[string]http.HandlerFunc{method: handler})
		if limited {
			endpoint = limiter.Handler(endpoint)
		}
		api.Handle(route, endpoint)
	}
	bind("/api/auth/register", "POST", h.Register, true)
	bind("/api/auth/login", "POST", h.Login, true)
	bind("/api/auth/forgot-password", "POST", h.ForgotPassword, true)
	bind("/api/auth/reset-password", "POST", h.ResetPassword, true)
	bind("/api/auth/verify", "POST", h.VerifyEmail, true)
	bind("/api/auth/resend-verification", "POST", h.ResendVerification, true)
	bind("/api/auth/logout", "POST", m.AccountLogout(h.Logout), false)
	bind("/api/auth/me", "GET", m.Auth(h.Me), false)
	api.Handle("/api/characters", methodHandler(map[string]http.HandlerFunc{
		"GET":  m.Auth(characters.List),
		"POST": m.Auth(characters.Create),
	}))
	bind("/api/characters/catalog", "GET", m.Auth(characters.Catalog), false)
	bind("/api/characters/profile", "GET", m.Auth(characters.Profile), false)
	bind("/api/account/achievements", "GET", m.Auth(characters.AccountAchievements), false)
	bind("/api/characters/active", "PUT", m.Auth(characters.SetActive), false)
	planets := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, http.StatusServiceUnavailable, "not_ready", "Каталог планет недоступен", nil)
	})
	navigation, travel := planets, planets
	locations, move := planets, planets
	if options.World != nil {
		planets = options.World.Planets
		navigation, travel = options.World.Navigation, options.World.Travel
		locations, move = options.World.Locations, options.World.Move
	}
	bind("/api/world/planets", "GET", m.Auth(planets), false)
	bind("/api/world/navigation", "GET", m.Auth(navigation), false)
	bind("/api/world/travel", "POST", m.Auth(travel), false)
	bind("/api/world/locations", "GET", m.Auth(locations), false)
	bind("/api/world/move", "POST", m.Auth(move), false)
	outposts := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, http.StatusServiceUnavailable, "not_ready", "Форпосты недоступны", nil)
	})
	strike := outposts
	if options.Outposts != nil {
		outposts, strike = options.Outposts.List, options.Outposts.Strike
	}
	bind("/api/world/outposts", "GET", m.Auth(outposts), false)
	bind("/api/world/outposts/strike", "POST", m.Auth(strike), false)
	npcs := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, http.StatusServiceUnavailable, "not_ready", "Список противников недоступен", nil)
	})
	if options.NPC != nil {
		npcs = options.NPC.List
	}
	bind("/api/npcs", "GET", m.Auth(npcs), false)
	abilities := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 503, "not_ready", "Список умений недоступен", nil)
	})
	if options.Abilities != nil {
		abilities = options.Abilities.List
	}
	bind("/api/abilities", "GET", m.Auth(abilities), false)
	registerCombatRoutes(api, options.Combat, m)
	craftView := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, http.StatusServiceUnavailable, "not_ready", "Ремесло временно недоступно", nil)
	})
	craftTrain, craftStart := craftView, craftView
	if options.Crafting != nil {
		craftView, craftTrain, craftStart = options.Crafting.View, options.Crafting.Train, options.Crafting.Start
	}
	bind("/api/crafting", "GET", m.Auth(craftView), false)
	bind("/api/crafting/train", "POST", m.Auth(craftTrain), false)
	bind("/api/crafting/start", "POST", m.Auth(craftStart), false)
	registerMerchantRoutes(api, options.Merchant, options.Inventory, m)
	registerEquipmentRoutes(api, options.Equipment, m)
	balances := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 503, "not_ready", "Кошелёк недоступен", nil)
	})
	history := balances
	if options.Wallet != nil {
		balances, history = options.Wallet.Balances, options.Wallet.History
	}
	bind("/api/wallet", "GET", m.Auth(balances), false)
	bind("/api/wallet/history", "GET", m.Auth(history), false)
	// Keep route/method semantics stable in test compositions without a social
	// service. The application always provides both handlers.
	unavailable := func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 503, "not_ready", "Социальный модуль недоступен", nil)
	}
	chat, send, remove, bans, ban, revoke, actions := http.HandlerFunc(unavailable), http.HandlerFunc(unavailable), http.HandlerFunc(unavailable), http.HandlerFunc(unavailable), http.HandlerFunc(unavailable), http.HandlerFunc(unavailable), http.HandlerFunc(unavailable)
	if options.Social != nil {
		chat, send, remove, bans, ban, revoke, actions = options.Social.Chat, options.Social.Send, options.Social.Delete, options.Social.Bans, options.Social.Ban, options.Social.Revoke, options.Social.Actions
	}
	api.Handle("/api/chat/messages", methodHandler(map[string]http.HandlerFunc{"GET": m.Auth(chat), "POST": m.Auth(send)}))
	bind("/api/chat/delete", "POST", m.Auth(remove), false)
	directory := http.HandlerFunc(unavailable)
	if options.Social != nil {
		directory = options.Social.Moderators
	}
	bind("/api/chat/moderators", "GET", m.Auth(directory), false)
	api.Handle("/api/moderation/bans", methodHandler(map[string]http.HandlerFunc{"GET": m.Auth(bans), "POST": m.Auth(ban)}))
	bind("/api/moderation/revoke", "POST", m.Auth(revoke), false)
	bind("/api/moderation/actions", "GET", m.Auth(actions), false)
	events := options.ChatEvents
	if events == nil {
		events = unavailable
	}
	bind("/api/chat/events", "GET", m.Auth(events), false)
	combatEvents := options.CombatEvents
	if combatEvents == nil {
		combatEvents = unavailable
	}
	bind("/api/battles/events", "GET", m.Auth(combatEvents), false)
	registerForumRoutes(api, options.Forum, m)
	registerPresenceRoutes(api, options.Presence, m)
	api.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 404, httpapi.CodeRouteNotFound, "API-маршрут не найден", nil)
	})
	mux := http.NewServeMux()
	mux.Handle("/healthz", methodHandler(map[string]http.HandlerFunc{"GET": handlers.Health, "HEAD": handlers.Health}))
	ready := handlers.Readiness(options.Ready, options.Lifecycle)
	mux.Handle("/readyz", methodHandler(map[string]http.HandlerFunc{"GET": ready, "HEAD": ready}))
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/api/chat/events" || r.URL.Path == "/api/battles/events" {
			// Bound cookie lookup/handshake; the upgraded connection uses the
			// application lifecycle and its own write/ping deadlines.
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			api.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		api.ServeHTTP(w, r.WithContext(ctx))
	})
	mux.Handle("/api/", apiHandler)
	mux.Handle("/api", apiHandler)
	mux.Handle("/", static)
	protection := http.NewCrossOriginProtection()
	if options.TrustedOrigin != "" {
		if err := protection.AddTrustedOrigin(options.TrustedOrigin); err != nil {
			return nil, err
		}
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 403, httpapi.CodeOriginForbidden, "Запрос с другого сайта запрещён", nil)
	}))
	protected := protection.Handler(mux)
	secured := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		protected.ServeHTTP(w, r)
	})
	return middleware.Observe(options.Logger, secured), nil
}

func methodHandler(endpoints map[string]http.HandlerFunc) http.Handler {
	methods := make([]string, 0, len(endpoints))
	for method := range endpoints {
		methods = append(methods, method)
	}
	sort.Strings(methods)
	allow := strings.Join(methods, ", ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		endpoint, ok := endpoints[r.Method]
		if !ok {
			w.Header().Set("Allow", allow)
			httpapi.WriteError(w, 405, httpapi.CodeMethodNotAllowed, "Метод не поддерживается", nil)
			return
		}
		endpoint(w, r)
	})
}
