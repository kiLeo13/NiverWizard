package httpevent

import (
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/app/event"
	"niverwizard/internal/transport/http/middleware"
)

type EventHandler struct {
	events *event.UseCases
}

func NewEventHandler(events *event.UseCases) *EventHandler {
	return &EventHandler{events: events}
}

func (h *EventHandler) Create(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req EventCreateRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	created, err := h.events.Create.Execute(c.Request().Context(), &event.CreateInput{
		ActorID: principal.User.ID,
		Params:  req.toDomain(),
	})
	if err != nil {
		return err
	}

	ev := fromEventDomain(created.Event, created.UserRole)
	return c.JSON(http.StatusOK, ev)
}
