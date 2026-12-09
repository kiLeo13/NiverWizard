package httppostalcode

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/domain/postalcode"
)

type Handler struct {
	service *postalcode.Service
}

func NewHandler(service *postalcode.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) FindByCEP(c *echo.Context) error {
	cep := postalcode.PostalCode(c.Param("cep"))

	details, err := h.service.FindByCEP(c.Request().Context(), cep)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, fromDomain(details))
}
