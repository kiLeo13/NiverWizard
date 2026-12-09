package http

import (
	"github.com/labstack/echo/v5"
	nethttp "net/http"
)

type errorEnvelope struct {
	Errors errorBody `json:"errors"`
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeError(c *echo.Context, ae *apiError) error {
	if c.Request().Method == nethttp.MethodHead {
		return c.NoContent(ae.status)
	}
	return c.JSON(ae.status, errorEnvelope{
		Errors: errorBody{
			Code:    ae.code,
			Message: ae.message,
			Fields:  ae.fields,
		},
	})
}
