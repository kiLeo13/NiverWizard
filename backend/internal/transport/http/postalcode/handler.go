package httppostalcode

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/app/location"
)

type Handler struct {
	postalcodes *location.GetPostalCodeUseCase
}

func NewHandler(postalcodes *location.GetPostalCodeUseCase) *Handler {
	return &Handler{postalcodes: postalcodes}
}

func (h *Handler) FindByCEP(c *echo.Context) error {
	cep := c.Param("cep")

	details, err := h.postalcodes.Execute(c.Request().Context(), &location.GetPostalCodeQuery{
		PostalCode: location.PostalCode(cep),
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, fromDomain(details))
}
