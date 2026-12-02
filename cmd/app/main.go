package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"gotest/internal/ability"
	"gotest/internal/auth"
	"gotest/internal/background"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/config"
	"gotest/internal/db"
	"gotest/internal/equipment"
	"gotest/internal/forum"
	"gotest/internal/handlers"
	"gotest/internal/inventory"
	"gotest/internal/mailer"
	"gotest/internal/merchant"
	"gotest/internal/middleware"
	"gotest/internal/notification"
	"gotest/internal/npc"
	"gotest/internal/observability"
	"gotest/internal/outpost"
	"gotest/internal/presence"
	"gotest/internal/realtime"
	"gotest/internal/routes"
	"gotest/internal/social"
	"gotest/internal/wallet"
	"gotest/internal/world"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		os.Exit(1)
	}
}

func applicationFailure(logger *slog.Logger, stage string, err error, details ...slog.Attr) error {
	attrs := append(observability.ErrorAttrs(err), slog.String("stage", stage))
	logger.LogAttrs(context.Background(), slog.LevelError, "application_failed", append(attrs, details...)...)
	return err
}

func run(logger *slog.Logger) error {
	flags := flag.NewFlagSet("app", flag.ContinueOnError)
	// Flag errors may echo arbitrary argument values. Only log controlled diagnostics.
	flags.SetOutput(io.Discard)
	envFile := flags.String("env-file", ".env", "dotenv file; relative data paths use its directory; empty disables file loading")
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stdout)
			fmt.Fprintln(os.Stdout, "Usage: app [-env-file path]")
			flags.PrintDefaults()
			return nil
		}
		return applicationFailure(logger, "arguments", err, slog.String("reason", "invalid arguments; use -help"))
	}
	if flags.NArg() != 0 {
		return applicationFailure(logger, "arguments", errors.New("unexpected arguments"), slog.String("reason", "unexpected arguments; use -help"))
	}
	options := config.Options{EnvFile: *envFile, OptionalEnvFile: true}
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "env-file" {
			options.OptionalEnvFile = false
		}
	})
	cfg, err := config.LoadWithOptions(options)
	if err != nil {
		// Config validation messages contain setting names and constraints, never values.
		return applicationFailure(logger, "configuration", err, slog.String("reason", err.Error()))
	}
	if cfg.Mail.Driver == "smtp" && cfg.Mail.From == "noreply@example.test" {
		return applicationFailure(logger, "mail_configuration", fmt.Errorf("MAIL_FROM must be set to a real sender for SMTP"), slog.String("setting", "MAIL_FROM"))
	}
	sender, err := mailer.New(cfg.Mail)
	if err != nil {
		return applicationFailure(logger, "mail_configuration", err, slog.String("reason", err.Error()))
	}
	cipher, err := notification.NewCipher(cfg.MailQueueKey)
	if err != nil {
		return applicationFailure(logger, "mail_queue_configuration", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := db.Open(startup, cfg.DatabaseURL)
	if err != nil {
		cancel()
		return applicationFailure(logger, "database", err)
	}
	defer pool.Close()
	queue := db.NewMailQueue(pool)
	err = queue.ValidateKey(startup, cipher.KeyID())
	cancel()
	if err != nil {
		return applicationFailure(logger, "mail_queue_configuration", err, slog.String("reason", "check migrations and MAIL_QUEUE_KEY for pending notifications"))
	}
	service := auth.NewService(db.NewAuthRepository(pool, cipher), auth.Options{SessionTTL: cfg.SessionTTL, RememberMeTTL: cfg.RememberMeTTL, VerificationTTL: cfg.VerificationTTL, PasswordResetTTL: cfg.PasswordResetTTL})
	worker := notification.NewWorker(queue, cipher, sender, func(ctx context.Context, job notification.Job, content notification.Content) error {
		return service.ProcessPasswordReset(ctx, auth.QueuedResetRequest{ID: job.ID, Lease: job.Lease, Email: content.Email})
	}, logger)
	characterService := character.NewService(db.NewCharacterRepository(pool))
	socialService := social.NewService(db.NewSocialRepository(pool))
	forumService := forum.NewService(db.NewForumRepository(pool))
	combatHub := realtime.NewCharacterHub(ctx, service, cfg.PublicURL)
	combatRepository := db.NewCombatRepository(pool).WithNotifications(combatHub.NotifyCharacter)
	combatWorker := combat.NewWorker(combatRepository, logger)
	outposts := db.NewOutpostRepository(pool)
	crafts := db.NewCraftingRepository(pool)
	hub := realtime.New(ctx, service, cfg.PublicURL)
	handler, err := routes.New(handlers.NewHandler(service, strings.HasPrefix(cfg.PublicURL, "https://"), service), handlers.NewCharacterHandler(characterService), middleware.NewMiddleware(service), routes.Options{
		StaticDir: cfg.StaticDir, RequireStatic: cfg.AppEnv == "production", TrustedOrigin: cfg.PublicURL, TrustedProxies: cfg.TrustedProxies, Logger: logger,
		Ready: pool.Ping, Lifecycle: ctx,
		Social: handlers.NewSocialHandler(socialService, hub.Notify), ChatEvents: hub.ServeHTTP,
		Forum:        handlers.NewForumHandler(forumService),
		Presence:     handlers.NewPresenceHandler(presence.NewService(db.NewPresenceRepository(pool))),
		World:        handlers.NewWorldHandler(world.NewService(db.NewWorldRepository(pool))),
		Outposts:     handlers.NewOutpostHandler(outposts),
		Crafting:     handlers.NewCraftingHandler(crafts),
		NPC:          handlers.NewNPCHandler(npc.NewService(db.NewNPCRepository(pool))),
		Wallet:       handlers.NewWalletHandler(wallet.NewService(db.NewWalletRepository(pool))),
		Merchant:     handlers.NewMerchantHandler(merchant.NewService(db.NewMerchantRepository(pool))),
		Inventory:    handlers.NewInventoryHandler(inventory.NewService(db.NewInventoryRepository(pool))),
		Equipment:    handlers.NewEquipmentHandler(equipment.NewService(db.NewEquipmentRepository(pool).WithNotifications(combatHub.NotifyCharacter))),
		Abilities:    handlers.NewAbilityHandler(ability.NewService(db.NewAbilityRepository(pool))),
		Combat:       handlers.NewCombatHandler(combat.NewService(combatRepository)),
		CombatEvents: combatHub.ServeHTTP,
	})
	if err != nil {
		return applicationFailure(logger, "routes", err, slog.String("reason", "cannot configure HTTP routes; check PUBLIC_URL and STATIC_DIR"))
	}
	server := &http.Server{Addr: ":" + cfg.AppPort, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelError)}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return applicationFailure(logger, "http_listen", err)
	}
	defer listener.Close()
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	combatDone := make(chan struct{})
	outpostDone := make(chan struct{})
	craftDone := make(chan struct{})
	go func() {
		defer close(craftDone)
		background.Deliver(workerCtx, crafts.DeliverOne, logger, "craft delivery failed")
	}()
	go func() { defer close(workerDone); worker.Run(workerCtx) }()
	go func() { defer close(combatDone); combatWorker.Run(workerCtx) }()
	go func() { defer close(outpostDone); outpost.DeliverRewards(workerCtx, outposts, logger) }()
	defer func() { stopWorker(); <-workerDone; <-combatDone; <-outpostDone; <-craftDone }()
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	logger.Info("http_started", "port", cfg.AppPort, "mail_driver", cfg.Mail.Driver)
	select {
	case err = <-finished:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return applicationFailure(logger, "http_serve", err)
	case <-ctx.Done():
		logger.Info("http_stopping")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err = server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return applicationFailure(logger, "http_shutdown", err)
		}
		logger.Info("http_stopped")
		return nil
	}
}
