package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	nethttp "net/http"
	s3store "niverwizard/internal/adapters/blobstore/aws/s3"
	localstore "niverwizard/internal/adapters/blobstore/local"
	imagemetaadapter "niverwizard/internal/adapters/exif/imagemeta"
	googleplaces "niverwizard/internal/adapters/gcp/places"
	"niverwizard/internal/adapters/hasher/password/argon2id"
	"niverwizard/internal/adapters/hasher/token/sha256"
	"niverwizard/internal/adapters/mysql"
	"niverwizard/internal/adapters/sqlite"
	"niverwizard/internal/adapters/viacep"
	"niverwizard/internal/app/appevent"
	appatt "niverwizard/internal/app/attachment"
	"niverwizard/internal/app/auth"
	"niverwizard/internal/app/location"
	"niverwizard/internal/config"
	"niverwizard/internal/domain/attachment"
	eventsvc "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/idgen"
	"niverwizard/internal/transport/cron"
	httptransport "niverwizard/internal/transport/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("application exited with error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := openDB(cfg.Database)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	ids, err := idgen.NewSnowflakeGenerator(cfg.IDs)
	if err != nil {
		return fmt.Errorf("init id generator: %w", err)
	}

	store, err := openBlobstore(ctx, cfg.BlobStore)
	if err != nil {
		return fmt.Errorf("open blobstore: %w", err)
	}

	httpDeps, err := buildHTTPDeps(cfg, db, ids, store, logger)
	if err != nil {
		return fmt.Errorf("build http dependencies: %w", err)
	}

	e, err := httptransport.NewServer(cfg.HTTP, logger, httpDeps)
	if err != nil {
		return fmt.Errorf("create http transport: %w", err)
	}

	if cfg.Environment == "dev" {
		e.Static("/static", cfg.HTTP.StaticBasePath)
	}

	cronRunner, err := newCronRunner(ctx, db, store, logger)
	if err != nil {
		return fmt.Errorf("create cron runner: %w", err)
	}
	cronRunner.Start()
	defer func() {
		if err := cronRunner.Shutdown(); err != nil {
			logger.Error("cron shutdown error", "error", err)
		}
	}()
	return serveHTTP(ctx, cfg, e)
}

func openDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	if cfg.Driver == "sqlite" {
		return sqlite.Open(cfg)
	} else {
		return mysql.Open(cfg)
	}
}

func buildHTTPDeps(
	cfg *config.Config,
	db *gorm.DB,
	ids *idgen.SnowflakeGenerator,
	store attachment.Blobstore,
	logger *slog.Logger,
) (*httptransport.Dependencies, error) {
	pwdHasher := argon2id.NewHasher()
	tokenHasher, err := sha256.NewHasher(cfg.Sess.TokenPepper)
	if err != nil {
		return nil, fmt.Errorf("init token hasher: %w", err)
	}

	searcher, err := googleplaces.NewClient(cfg.Places)
	if err != nil {
		return nil, fmt.Errorf("init googleplaces: %w", err)
	}

	// Repos
	userRepo := mysql.NewUserRepository(db)
	sessRepo := mysql.NewSessionRepository(db)
	eventRepo := mysql.NewEventRepository(db)
	attachmentRepo := mysql.NewAttachmentRepository(db)

	// Services
	userService := user.NewService(userRepo, pwdHasher, ids)
	sessService := session.NewService(
		sessRepo, cfg.Sess.Expiration, cfg.Sess.HardExpiration, cfg.Sess.SlideThreshold, tokenHasher, ids,
	)
	eventService := eventsvc.NewService(eventRepo, ids)
	attachmentService := attachment.NewService(attachmentRepo, store, ids, logger)

	return &httptransport.Dependencies{
		Users:    userService,
		Auth:     &auth.UseCases{Login: auth.NewLoginUseCase(userService, sessService)},
		Sessions: sessService,
		Event:    eventService,
		Events: &appevent.UseCases{
			Create:           appevent.NewCreateUseCase(eventService, eventRepo),
			Update:           appevent.NewUpdateUseCase(eventService),
			List:             appevent.NewListUseCase(eventService, userRepo),
			ListMembers:      appevent.NewListMembersUseCase(eventRepo, eventRepo, userRepo),
			Upload:           appevent.NewUploadUseCase(eventRepo, attachmentService, logger),
			DeleteAttachment: appevent.NewDeleteAttachmentUseCase(eventRepo, attachmentService),
			ListAttachments:  appevent.NewListAttachmentsUseCase(eventRepo, userRepo, attachmentRepo),
			Get:              appevent.NewGetUseCase(eventService, userRepo, eventRepo),
		},
		Location: &location.UseCases{
			PlaceSearch: location.NewSearchPlacesUseCase(searcher),
			PostalCodes: location.NewGetPostalCodeUseCase(viacep.NewClient()),
		},
	}, nil
}

func openBlobstore(ctx context.Context, cfg config.BlobStoreConfig) (attachment.Blobstore, error) {
	switch {
	case cfg.S3Bucket != "":
		return s3store.New(ctx, cfg)
	case cfg.LocalPath != "":
		return localstore.New(cfg)
	default:
		return nil, errors.New("blobstore not configured: set either S3Bucket or LocalPath")
	}
}

func newCronRunner(
	ctx context.Context,
	db *gorm.DB,
	store attachment.Blobstore,
	logger *slog.Logger,
) (*cron.Runner, error) {
	runner, err := cron.NewRunner(ctx, logger, time.UTC, 15*time.Second)
	if err != nil {
		return nil, err
	}

	attRepo := mysql.NewAttachmentRepository(db)
	exifExtractor := imagemetaadapter.NewExtractor()
	extractExifUC := appatt.NewExtractExifUseCase(attRepo, store, exifExtractor, logger)

	if err := runner.Register(cron.NewExifJob(extractExifUC)); err != nil {
		return nil, err
	}

	return runner, nil
}

func serveHTTP(ctx context.Context, cfg *config.Config, e *echo.Echo) error {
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

	if err := sc.Start(ctx, e); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}
