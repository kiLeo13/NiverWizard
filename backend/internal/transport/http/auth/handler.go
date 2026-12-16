package httpauth

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"net/netip"
	"niverwizard/internal/app/auth"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/transport/http/middleware"
)

const headerConnIP = "CF-Connecting-IP"

type Handler struct {
	service *session.Service
	login   *auth.LoginUseCase
}

func NewHandler(service *session.Service, login *auth.LoginUseCase) *Handler {
	return &Handler{service: service, login: login}
}

func (h *Handler) CreateSession(c *echo.Context) error {
	var req CreateAuthRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	sess, err := h.login.Execute(c.Request().Context(), &auth.LoginCommand{
		Username:  req.Username,
		Password:  req.Password,
		UserAgent: c.Request().UserAgent(),
		ClientIP:  resolveClientIP(c),
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, fromDomain(sess))
}

func (h *Handler) DeleteSession(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	if err := h.service.RevokeByID(c.Request().Context(), principal.Session.ID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) GlobalSignout(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	if err := h.service.RevokeAllForUser(c.Request().Context(), principal.User.ID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func resolveClientIP(c *echo.Context) netip.Addr {
	if ip := parseIP(c.Request().Header.Get(headerConnIP)); ip.IsValid() {
		return ip
	}
	if ip := parseIP(c.RealIP()); ip.IsValid() {
		return ip
	}
	return netip.IPv4Unspecified()
}

func parseIP(raw string) netip.Addr {
	if ip, err := netip.ParseAddr(raw); err == nil {
		return ip.Unmap()
	}
	if ap, err := netip.ParseAddrPort(raw); err == nil {
		return ap.Addr().Unmap()
	}
	return netip.Addr{}
}
