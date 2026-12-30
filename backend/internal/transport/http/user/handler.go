package httpuser

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/transport/http/middleware"
	"strings"
)

type Handler struct {
	service *user.Service
}

func NewUserHandler(service *user.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateUser(c *echo.Context) error {
	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	created, err := h.service.Create(c.Request().Context(), req.toDomain())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, FromDomain(created))
}

func (h *Handler) Me(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}
	return c.JSON(http.StatusOK, FromDomain(principal.User))
}

func (h *Handler) FindByID(c *echo.Context) error {
	var req GetUserRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(&req); err != nil {
		return err
	}

	resp, err := h.service.FindByID(c.Request().Context(), req.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, FromDomain(resp))
}

func (h *Handler) FindByUsername(c *echo.Context) error {
	username := strings.TrimSpace(c.Param("username"))
	u, err := h.service.FindByUsername(c.Request().Context(), username)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, FromDomain(u))
}

func (h *Handler) UpdateMe(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req UpdateMeRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	updated, err := h.service.UpdateProfile(c.Request().Context(), principal.User.ID, req.toDomain())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, FromDomain(updated))
}

func (h *Handler) Search(c *echo.Context) error {
	req := SearchUserRequest{
		Limit: 20,
	}
	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Query = sanitizeQuery(req.Query)
	if err := c.Validate(&req); err != nil {
		return err
	}

	results, err := h.service.Search(c.Request().Context(), req.toDomain())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromSearchDomain(results))
}

func sanitizeQuery(q string) string {
	query := strings.TrimSpace(q)
	query = strings.ToLower(query)
	return query
}
