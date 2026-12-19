package main

import (
	"context"
	"errors"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
	"log/slog"
	nethttp "net/http"
	googleplaces "niverwizard/internal/adapters/gcp/places"
	"niverwizard/internal/adapters/hasher/password/argon2id"
	"niverwizard/internal/adapters/hasher/token/sha256"
	"niverwizard/internal/adapters/mysql"
	"niverwizard/internal/adapters/sqlite"
	"niverwizard/internal/adapters/viacep"
	"niverwizard/internal/app/auth"
	"niverwizard/internal/app/event"
	"niverwizard/internal/app/location"
	"niverwizard/internal/config"
	eventsvc "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/idgen"
	httptransport "niverwizard/internal/transport/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	db, err := openDB(cfg.Database)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}

	ids, err := idgen.NewSnowflakeGenerator(cfg.IDs)
	if err != nil {
		logger.Error("init id generator", "error", err)
		os.Exit(1)
	}

	// Hashers
	pwdHasher := argon2id.NewHasher()
	tokenHasher, err := sha256.NewHasher(cfg.Sess.TokenPepper)
	if err != nil {
		logger.Error("init token hasher", "error", err)
		os.Exit(1)
	}

	// Place Searcher
	searcher, err := googleplaces.NewClient(cfg.Places)
	if err != nil {
		logger.Error("init googleplaces", "error", err)
		os.Exit(1)
	}

	// Repos
	userRepo := mysql.NewUserRepository(db)
	sessRepo := mysql.NewSessionRepository(db)
	eventRepo := mysql.NewEventRepository(db)

	// Service
	userService := user.NewService(userRepo, pwdHasher, ids)
	sessService := session.NewService(
		sessRepo, cfg.Sess.Expiration, cfg.Sess.HardExpiration, cfg.Sess.SlideThreshold, tokenHasher, ids,
	)
	eventService := eventsvc.NewService(eventRepo, ids)

	// Use Cases
	loginUseCase := auth.NewLoginUseCase(userService, sessService)
	postalCodeUseCase := location.NewGetPostalCodeUseCase(viacep.NewClient())
	placeSearcherUseCase := location.NewSearchPlacesUseCase(searcher)
	createEventUseCase := event.NewCreateUseCase(eventService, eventRepo)
	updateEventUseCase := event.NewUpdateUseCase(eventService)
	listEventUseCase := event.NewListUseCase(eventService, userRepo)
	listEventMembersUseCase := event.NewListMembersUseCase(eventRepo, eventRepo, userRepo)

	e, err := httptransport.NewServer(cfg.HTTP, logger, &httptransport.Dependencies{
		Users:    userService,
		Auth:     &auth.UseCases{Login: loginUseCase},
		Sessions: sessService,
		Event:    eventService,
		Events: &event.UseCases{
			Create:      createEventUseCase,
			Update:      updateEventUseCase,
			List:        listEventUseCase,
			ListMembers: listEventMembersUseCase,
		},
		Location: &location.UseCases{
			PlaceSearch: placeSearcherUseCase,
			PostalCodes: postalCodeUseCase,
		},
	})
	if err != nil {
		logger.Error("create http transport", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sc := echo.StartConfig{
		Address:         cfg.HTTP.Addr,
		HideBanner:      true,
		GracefulTimeout: 10 * time.Second,
		BeforeServeFunc: func(s *nethttp.Server) error {
			s.ReadHeaderTimeout = cfg.HTTP.ReadHeaderTimeout
			s.ReadTimeout = cfg.HTTP.ReadTimeout
			s.WriteTimeout = cfg.HTTP.WriteTimeout
			s.IdleTimeout = cfg.HTTP.IdleTimeout
			return nil
		},
	}

	if cfg.Environment == "dev" {
		e.Static("/static", cfg.HTTP.StaticBasePath)
	}

	if err = sc.Start(ctx, e); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func openDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	if cfg.Driver == "sqlite" {
		return sqlite.Open(cfg)
	} else {
		return mysql.Open(cfg)
	}
}
