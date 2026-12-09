package httpuser

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/transport/http/middleware"
	"strings"
)

type UserHandler struct {
	service *user.Service
}

func NewUserHandler(service *user.Service) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(c *echo.Context) error {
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
	return c.JSON(http.StatusCreated, fromDomain(created))
}

func (h *UserHandler) Me(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}
	return c.JSON(http.StatusOK, fromDomain(principal.User))
}

func (h *UserHandler) FindByID(c *echo.Context) error {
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
	return c.JSON(http.StatusOK, fromDomain(resp))
}

func (h *UserHandler) UpdateMe(c *echo.Context) error {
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
	return c.JSON(http.StatusOK, fromDomain(updated))
}

func (h *UserHandler) Search(c *echo.Context) error {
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
	query = strings.ReplaceAll(query, " ", "")
	return query
}
