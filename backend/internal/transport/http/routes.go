package http

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"niverwizard/internal/config"
	"niverwizard/internal/transport/http/auth"

	authmw "niverwizard/internal/transport/http/middleware"
	httppostalcode "niverwizard/internal/transport/http/postalcode"
	httpuser "niverwizard/internal/transport/http/user"
)

func registerRoutes(e *echo.Echo, cfg config.HTTPConfig, deps *Dependencies) {
	userHandler := httpuser.NewUserHandler(deps.Users)
	authHandler := httpauth.NewHandler(deps.Sessions, deps.Auth.Login)
	postalCodeHandler := httppostalcode.NewHandler(deps.PostalCodes)

	textLimit := middleware.BodyLimit(cfg.MaxTextBodyBytes)
	//blobLimit := middleware.BodyLimit(cfg.MaxMultipartBodyBytes)
	reqSession := authmw.RequireSession(deps.Sessions, deps.Users)

	// Public endpoints
	public := e.Group("/api/v1")
	public.POST("/users", userHandler.CreateUser, textLimit)

	public.POST("/auth/login", authHandler.CreateSession, textLimit)

	// Protected endpoints
	protected := e.Group("/api/v1", reqSession)
	protected.DELETE("/auth/sessions/current", authHandler.DeleteSession)
	protected.DELETE("/auth/sessions/all", authHandler.GlobalSignout)

	protected.GET("/users/me", userHandler.Me)
	protected.GET("/users/:id", userHandler.FindByID)
	protected.PATCH("/users/me", userHandler.UpdateMe, textLimit)
	protected.GET("/users/search", userHandler.Search)

	protected.GET("/postal-codes/:cep", postalCodeHandler.FindByCEP)
}
