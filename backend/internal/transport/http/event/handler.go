package httpevent

import (
	"github.com/labstack/echo/v5"
	"net/http"
	appevent "niverwizard/internal/app/event"
	"niverwizard/internal/domain/event"
	"niverwizard/internal/transport/http/middleware"
	"strconv"
	"strings"
)

type EventHandler struct {
	events     *appevent.UseCases
	service    *event.Service
	cdnBaseURL string
}

func NewEventHandler(
	events *appevent.UseCases,
	service *event.Service,
	cdnBaseURL string,
) *EventHandler {
	return &EventHandler{
		events:     events,
		service:    service,
		cdnBaseURL: cdnBaseURL,
	}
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

	created, err := h.events.Create.Execute(c.Request().Context(), req.toDomain(principal.User.ID))
	if err != nil {
		return err
	}

	ev := fromEventDomain(created)
	return c.JSON(http.StatusOK, ev)
}

func (h *EventHandler) Update(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req EventUpdateRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req.validationInput()); err != nil {
		return err
	}

	params, err := req.toDomain(principal.User.ID)
	if err != nil {
		return err
	}
	updated, err := h.events.Update.Execute(c.Request().Context(), params)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromEventDomain(updated))
}

func (h *EventHandler) Delete(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventDeleteRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	err := h.service.Delete(c.Request().Context(), principal.User.ID, req.EventID)
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EventHandler) ListByNamespace(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	req := eventListRequest{Limit: 20}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	res, err := h.events.List.Execute(c.Request().Context(), &event.ListParams{
		Namespace:   req.Namespace,
		RequesterID: principal.User.ID,
		Limit:       req.Limit,
		AfterID:     req.After,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromListResultDomain(res))
}

func (h *EventHandler) GetByID(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventGetRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	ev, err := h.events.Get.Execute(c.Request().Context(), &appevent.GetInput{
		Namespace: req.Namespace,
		Slug:      req.Slug,
		ActorID:   principal.User.ID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromEventDomain(ev))
}

func (h *EventHandler) AddMember(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventMemberToggleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	err := h.service.AddMember(c.Request().Context(), &event.MemberToggleParams{
		ActorID:  principal.User.ID,
		EventID:  req.EventID,
		MemberID: req.MemberID,
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EventHandler) RemoveMember(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventMemberToggleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	err := h.service.RemoveMember(c.Request().Context(), &event.MemberToggleParams{
		ActorID:  principal.User.ID,
		EventID:  req.EventID,
		MemberID: req.MemberID,
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EventHandler) ListMembers(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventMemberListRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	view, err := h.events.ListMembers.Execute(c.Request().Context(), &appevent.ListMembersInput{
		Namespace:   req.Namespace,
		EventSlug:   req.EventSlug,
		RequesterID: principal.User.ID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromMemberListView(view))
}

func (h *EventHandler) CreateAttachment(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	eventID, err := strconv.ParseInt(c.Param("event_id"), 10, 64)
	if err != nil || eventID < 1 {
		return echo.ErrBadRequest
	}

	filename := strings.TrimSpace(c.Request().Header.Get("X-Filename"))
	contentType := strings.TrimSpace(c.Request().Header.Get("Content-Type"))
	if filename == "" || contentType == "" || c.Request().ContentLength == 0 {
		return echo.ErrBadRequest
	}
	if c.Request().ContentLength < 0 {
		return echo.NewHTTPError(http.StatusLengthRequired, http.StatusText(http.StatusLengthRequired))
	}

	created, err := h.events.Upload.Execute(c.Request().Context(), &appevent.UploadInput{
		ActorID:     principal.User.ID,
		EventID:     eventID,
		Filename:    filename,
		ContentType: contentType,
		SizeBytes:   c.Request().ContentLength,
		Reader:      c.Request().Body,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, fromGalleryAttachmentDomain(created, h.cdnBaseURL))
}

func (h *EventHandler) DeleteAttachment(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	eventID, err := strconv.ParseInt(c.Param("event_id"), 10, 64)
	if err != nil || eventID < 1 {
		return echo.ErrBadRequest
	}
	attachmentID, err := strconv.ParseInt(c.Param("att_id"), 10, 64)
	if err != nil || attachmentID < 1 {
		return echo.ErrBadRequest
	}

	if err = h.events.DeleteAttachment.Execute(c.Request().Context(), &appevent.DeleteAttachmentInput{
		ActorID:      principal.User.ID,
		EventID:      eventID,
		AttachmentID: attachmentID,
	}); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EventHandler) ListAttachments(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	req := eventGalleryListRequest{Limit: 20}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	result, err := h.events.ListAttachments.Execute(c.Request().Context(), &appevent.ListAttachmentsInput{
		Namespace:   req.Namespace,
		EventSlug:   req.EventSlug,
		Limit:       req.Limit,
		AfterID:     req.After,
		RequesterID: principal.User.ID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromGalleryListDomain(result, h.cdnBaseURL))
}
