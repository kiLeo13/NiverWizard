package httplocation

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/app/location"
	"strings"
)

type Handler struct {
	postalcodes *location.GetPostalCodeUseCase
	places      *location.SearchPlacesUseCase
}

func NewHandler(postalcodes *location.GetPostalCodeUseCase, places *location.SearchPlacesUseCase) *Handler {
	return &Handler{postalcodes: postalcodes, places: places}
}

func (h *Handler) FindByCEP(c *echo.Context) error {
	cep := c.Param("cep")

	details, err := h.postalcodes.Execute(c.Request().Context(), &location.GetPostalCodeInput{
		PostalCode: location.PostalCode(cep),
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, fromPostalCodeDetails(details))
}

func (h *Handler) SearchPlace(c *echo.Context) error {
	req := SearchPlaceRequest{Limit: 10}
	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Query = sanitizeQuery(req.Query)
	if err := c.Validate(&req); err != nil {
		return err
	}

	results, err := h.places.Execute(c.Request().Context(), &location.SearchPlacesInput{
		Query: req.Query,
		Limit: req.Limit,
	})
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
