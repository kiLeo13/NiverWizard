package http

import (
	"github.com/labstack/echo/v5"
	"log/slog"
	"niverwizard/internal/app/auth"
	appevent "niverwizard/internal/app/event"
	"niverwizard/internal/app/location"
	"niverwizard/internal/config"
	"niverwizard/internal/domain/event"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/transport/http/i18n"
	"niverwizard/internal/transport/http/validation"
)

type Dependencies struct {
	Users       *user.Service
	Sessions    *session.Service
	Location    *location.UseCases
	Events      *appevent.UseCases
	Event       *event.Service
	Auth        *auth.UseCases
	Attachments *appevent.UploadUseCase
}

func NewServer(cfg config.HTTPConfig, logger *slog.Logger, deps *Dependencies) (*echo.Echo, error) {
	bundle, err := i18n.New()
	if err != nil {
		return nil, err
	}

	v, err := validation.New(bundle)
	if err != nil {
		return nil, err
	}

	e := echo.NewWithConfig(echo.Config{
		Logger:                       logger,
		Validator:                    v,
		HTTPErrorHandler:             newErrorHandler(logger, v, bundle),
		NoGroupAutoRegister404Routes: true,
	})

	registerMiddleware(e, logger)
	registerRoutes(e, cfg, deps)

	return e, nil
}
