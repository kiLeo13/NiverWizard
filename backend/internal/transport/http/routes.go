package http

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"niverwizard/internal/config"
	"niverwizard/internal/transport/http/auth"
	httpevent "niverwizard/internal/transport/http/event"

	httplocation "niverwizard/internal/transport/http/location"
	authmw "niverwizard/internal/transport/http/middleware"
	httpuser "niverwizard/internal/transport/http/user"
)

func registerRoutes(e *echo.Echo, cfg config.HTTPConfig, deps *Dependencies) {
	userHandler := httpuser.NewUserHandler(deps.Users)
	authHandler := httpauth.NewHandler(deps.Sessions, deps.Auth.Login)
	eventHandler := httpevent.NewEventHandler(deps.Events, deps.Event, cfg.CDNBaseURL)
	locationHandler := httplocation.NewHandler(deps.Location.PostalCodes, deps.Location.PlaceSearch)

	textLimit := middleware.BodyLimit(cfg.MaxTextBodyBytes)
	blobLimit := middleware.BodyLimit(cfg.MaxMultipartBodyBytes)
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
	protected.GET("/users/by-username/:username", userHandler.FindByUsername)
	protected.PATCH("/users/me", userHandler.UpdateMe, textLimit)
	protected.GET("/users/:id", userHandler.FindByID)
	protected.GET("/users", userHandler.Search)

	protected.POST("/events", eventHandler.Create, textLimit)

	protected.PATCH("/namespaces/:namespace/events/:slug", eventHandler.Update, textLimit)
	protected.DELETE("/namespaces/:namespace/events/:slug", eventHandler.Delete)
	protected.PUT("/namespaces/:namespace/events/:slug/members/:member_id", eventHandler.AddMember)
	protected.DELETE("/namespaces/:namespace/events/:slug/members/:member_id", eventHandler.RemoveMember)
	protected.POST("/namespaces/:namespace/events/:slug/attachments", eventHandler.CreateAttachment, blobLimit)
	protected.DELETE("/namespaces/:namespace/events/:slug/attachments/:att_id", eventHandler.DeleteAttachment)
	protected.GET("/namespaces/:namespace/events", eventHandler.ListByNamespace)
	protected.GET("/namespaces/:namespace/events/:slug", eventHandler.GetByID)
	protected.GET("/namespaces/:namespace/events/:slug/members", eventHandler.ListMembers)
	protected.GET("/namespaces/:namespace/events/:slug/attachments", eventHandler.ListAttachments)
	protected.PATCH("/namespaces/:namespace/events/:slug/members/me", eventHandler.UpdateMe, textLimit)

	protected.GET("/locations/search", locationHandler.SearchPlace)
	protected.GET("/locations/cep/:cep", locationHandler.FindByCEP)
}
