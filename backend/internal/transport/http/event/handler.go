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

type Handler struct {
	events     *appevent.UseCases
	service    *event.Service
	cdnBaseURL string
}

func NewEventHandler(
	events *appevent.UseCases,
	service *event.Service,
	cdnBaseURL string,
) *Handler {
	return &Handler{
		events:     events,
		service:    service,
		cdnBaseURL: cdnBaseURL,
	}
}

func (h *Handler) Create(c *echo.Context) error {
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

	zero := int64(0)
	ev := fromEventDomain(created, &zero)
	return c.JSON(http.StatusOK, ev)
}

func (h *Handler) Update(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req EventUpdateRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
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
	return c.JSON(http.StatusOK, fromEventDomain(updated, nil))
}

func (h *Handler) Delete(c *echo.Context) error {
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

	err := h.service.Delete(c.Request().Context(), &event.DeleteParams{
		ActorID:   principal.User.ID,
		Namespace: req.Namespace,
		Slug:      req.Slug,
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) ListByNamespace(c *echo.Context) error {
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

func (h *Handler) GetByID(c *echo.Context) error {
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

	result, err := h.events.Get.Execute(c.Request().Context(), &event.GetParams{
		Namespace: req.Namespace,
		Slug:      req.Slug,
		ActorID:   principal.User.ID,
	})
	if err != nil {
		return err
	}

	resp := fromEventDomain(result.Event, result.GalleryUsedBytes)
	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) AddMember(c *echo.Context) error {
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
		ActorID:   principal.User.ID,
		Namespace: req.Namespace,
		Slug:      req.Slug,
		MemberID:  req.MemberID,
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) RemoveMember(c *echo.Context) error {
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
		ActorID:   principal.User.ID,
		Namespace: req.Namespace,
		Slug:      req.Slug,
		MemberID:  req.MemberID,
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) ListMembers(c *echo.Context) error {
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

func (h *Handler) CreateAttachment(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	namespace := strings.TrimSpace(c.Param("namespace"))
	eventSlug := strings.TrimSpace(c.Param("slug"))
	if namespace == "" || eventSlug == "" {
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
		Namespace:   namespace,
		Slug:        eventSlug,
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

func (h *Handler) DeleteAttachment(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	namespace := strings.TrimSpace(c.Param("namespace"))
	eventSlug := strings.TrimSpace(c.Param("slug"))
	if namespace == "" || eventSlug == "" {
		return echo.ErrBadRequest
	}
	attachmentID, err := strconv.ParseInt(c.Param("att_id"), 10, 64)
	if err != nil || attachmentID < 1 {
		return echo.ErrBadRequest
	}

	if err = h.events.DeleteAttachment.Execute(c.Request().Context(), &appevent.DeleteAttachmentInput{
		ActorID:      principal.User.ID,
		Namespace:    namespace,
		Slug:         eventSlug,
		AttachmentID: attachmentID,
	}); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) ListAttachments(c *echo.Context) error {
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

func (h *Handler) UpdateMe(c *echo.Context) error {
	principal, ok := middleware.PrincipalFromContext(c)
	if !ok {
		return echo.ErrUnauthorized
	}

	var req eventSelfUpdateRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	member, err := h.service.UpdateMember(c.Request().Context(), &event.UpdateMemberParams{
		Namespace:  req.Namespace,
		Slug:       req.EventSlug,
		RSVPStatus: req.RSVPStatus,
		MemberID:   principal.User.ID,
		ActorID:    principal.User.ID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, fromMemberDomain(member))
}
