package httpevent

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"niverwizard/internal/app/appevent"
	"niverwizard/internal/domain/event"
	"niverwizard/internal/richtext"
	httplocation "niverwizard/internal/transport/http/location"
	httpuser "niverwizard/internal/transport/http/user"
)

const (
	mapsEmbedQueryURLTemplate = "https://maps.google.com/maps?q=%s&z=16&output=embed"
	mapsEmbedCIDURLTemplate   = "https://maps.google.com/maps?cid=%s&z=16&output=embed"
	mapsSearchURLTemplate     = "https://www.google.com/maps/search/?api=1&query=%s"
	mapsPlaceURLTemplate      = "https://www.google.com/maps/search/?api=1&query=%s&query_place_id=%s"
	addressQueryTemplate      = "%s, %s - %s, %s - %s, %s"
)

type EventResponse struct {
	ID            string                 `json:"id"`
	OwnerID       string                 `json:"owner_id"`
	Slug          string                 `json:"slug"`
	Name          string                 `json:"name"`
	Overview      *richtext.Document     `json:"overview"`
	PlaylistURL   *string                `json:"playlist_url"`
	IsDraft       *bool                  `json:"is_draft,omitempty"`
	GalleryStatus *galleryStatusResponse `json:"gallery_status,omitempty"`
	AllowsUploads bool                   `json:"allows_uploads"`
	StartsAt      string                 `json:"starts_at"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`

	Location *LocationResponse `json:"location"`
}

func fromOwnerEventDomain(e *event.Event) *EventResponse {
	return fromEventDomain(e, true)
}

func fromEventDomain(e *event.Event, isOwner bool) *EventResponse {
	if e == nil {
		return nil
	}

	var isDraft *bool
	if isOwner {
		isDraft = &e.IsDraft
	}

	return &EventResponse{
		ID:            strconv.FormatInt(e.ID, 10),
		OwnerID:       strconv.FormatInt(e.OwnerID, 10),
		Slug:          e.Slug,
		Name:          e.Name,
		Overview:      e.Overview,
		PlaylistURL:   e.PlaylistURL,
		IsDraft:       isDraft,
		AllowsUploads: e.AllowsUploads,
		StartsAt:      e.StartsAt.UTC().Format(time.RFC3339),
		CreatedAt:     e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     e.UpdatedAt.UTC().Format(time.RFC3339),

		Location: fromLocationDomain(e.Location, isOwner),
	}
}

func fromEventView(v *appevent.EventView) *EventResponse {
	if v == nil || v.Event == nil {
		return nil
	}

	ev := fromEventDomain(v.Event, v.IsOwner)
	ev.GalleryStatus = fromGalleryStatus(v.Gallery)
	return ev
}

type galleryStatusResponse struct {
	Count   int                     `json:"count"`
	Storage *galleryStorageResponse `json:"storage,omitempty"`
}

type galleryStorageResponse struct {
	UsedBytes int64 `json:"used_bytes"`
	MaxBytes  int64 `json:"max_bytes"`
}

func fromGalleryStatus(s *appevent.GalleryStatus) *galleryStatusResponse {
	if s == nil {
		return nil
	}

	var storage *galleryStorageResponse
	if s.Storage != nil {
		storage = &galleryStorageResponse{
			UsedBytes: s.Storage.UsedBytes,
			MaxBytes:  s.Storage.MaxBytes,
		}
	}

	return &galleryStatusResponse{
		Count:   s.Count,
		Storage: storage,
	}
}

type eventSummaryResponse struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	IsDraft  *bool  `json:"is_draft,omitempty"`
	StartsAt string `json:"starts_at"`
}

func fromEventSummaryDomain(e *event.Event, isOwner bool) *eventSummaryResponse {
	if e == nil {
		return nil
	}

	var isDraft *bool
	if isOwner {
		isDraft = &e.IsDraft
	}

	return &eventSummaryResponse{
		ID:       strconv.FormatInt(e.ID, 10),
		Slug:     e.Slug,
		Name:     e.Name,
		IsDraft:  isDraft,
		StartsAt: e.StartsAt.UTC().Format(time.RFC3339),
	}
}

type eventListResponse struct {
	Events  []*eventSummaryResponse `json:"events"`
	HasMore bool                    `json:"has_more"`
}

func fromListResultDomain(l *event.ListResult) *eventListResponse {
	if l == nil {
		return nil
	}

	events := make([]*eventSummaryResponse, len(l.Events))
	for i, e := range l.Events {
		events[i] = fromEventSummaryDomain(e, l.IsOwner)
	}
	return &eventListResponse{
		Events:  events,
		HasMore: l.HasMore,
	}
}

type LocationResponse struct {
	EmbedURL string `json:"embed_url"`
	MapsURL  string `json:"maps_url"`
	*httplocation.Place
}

func fromLocationDomain(l *event.Location, isOwner bool) *LocationResponse {
	if l == nil {
		return nil
	}

	place := httplocation.FromPlaceDomain(l)
	if !isOwner {
		place.IsSensitive = nil
	}

	return &LocationResponse{
		Place:    place,
		EmbedURL: buildEmbedURL(l),
		MapsURL:  buildMapsURL(l),
	}
}

type eventMemberResponse struct {
	EventID    string `json:"event_id"`
	UserID     string `json:"user_id"`
	Role       string `json:"role"`
	RSVPStatus string `json:"rsvp_status"`
	AddedAt    string `json:"added_at"`
	UpdatedAt  string `json:"updated_at"`
}

func fromMemberDomain(m *event.Member) *eventMemberResponse {
	if m == nil {
		return nil
	}
	return &eventMemberResponse{
		EventID:    strconv.FormatInt(m.EventID, 10),
		UserID:     strconv.FormatInt(m.UserID, 10),
		Role:       string(m.Role),
		RSVPStatus: string(m.RSVPStatus),
		AddedAt:    m.AddedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  m.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

type eventMemberView struct {
	*eventMemberResponse
	User *httpuser.UserResponse `json:"user"`
}

type eventMemberListResponse struct {
	Members []*eventMemberView     `json:"members"`
	Owner   *httpuser.UserResponse `json:"owner"`
}

func fromMemberListView(view *appevent.MemberListView) *eventMemberListResponse {
	if view == nil {
		return nil
	}

	members := make([]*eventMemberView, len(view.Members))
	for i, member := range view.Members {
		members[i] = &eventMemberView{
			eventMemberResponse: &eventMemberResponse{
				EventID:    strconv.FormatInt(member.EventID, 10),
				UserID:     strconv.FormatInt(member.UserID, 10),
				Role:       string(member.Role),
				RSVPStatus: string(member.RSVPStatus),
				AddedAt:    member.AddedAt.UTC().Format(time.RFC3339),
				UpdatedAt:  member.UpdatedAt.UTC().Format(time.RFC3339),
			},
			User: httpuser.FromDomain(member.User),
		}
	}

	return &eventMemberListResponse{
		Members: members,
		Owner:   httpuser.FromDomain(view.Owner),
	}
}

type eventGalleryListResponse struct {
	Attachments []*GalleryAttachmentResponse `json:"attachments"`
	HasMore     bool                         `json:"has_more"`
}

func fromGalleryListDomain(o *appevent.ListAttachmentsOutput, baseURL string) *eventGalleryListResponse {
	if o == nil {
		return nil
	}

	items := make([]*GalleryAttachmentResponse, len(o.Attachments))
	for i, att := range o.Attachments {
		items[i] = fromGalleryAttachmentDomain(att, baseURL)
	}

	return &eventGalleryListResponse{
		Attachments: items,
		HasMore:     o.HasMore,
	}
}

func buildEmbedURL(l *event.Location) string {
	if l == nil {
		return ""
	}
	if cid := trimOptional(l.MapsCID); cid != "" {
		return fmt.Sprintf(mapsEmbedCIDURLTemplate, url.QueryEscape(cid))
	}
	q := buildLocationQuery(l)
	if q == "" {
		return ""
	}
	return fmt.Sprintf(mapsEmbedQueryURLTemplate, q)
}

func buildMapsURL(l *event.Location) string {
	if l == nil {
		return ""
	}
	q := buildLocationQuery(l)
	if q == "" {
		return ""
	}
	if placeID := trimOptional(l.PlaceID); placeID != "" {
		return fmt.Sprintf(mapsPlaceURLTemplate, q, url.QueryEscape(placeID))
	}
	return fmt.Sprintf(mapsSearchURLTemplate, q)
}

func buildLocationQuery(l *event.Location) string {
	name := strings.TrimSpace(l.Name)
	var address string
	if l.Address != nil {
		a := l.Address
		address = strings.TrimSpace(fmt.Sprintf(addressQueryTemplate, a.Street, a.Number, a.Neighborhood, a.City, a.State, a.ZipCode))
	}

	switch {
	case name != "" && address != "":
		return url.QueryEscape(name + ", " + address)
	case name != "":
		return url.QueryEscape(name)
	case address != "":
		return url.QueryEscape(address)
	case l.Latitude != nil && l.Longitude != nil:
		return fmt.Sprintf("%.6f,%.6f", *l.Latitude, *l.Longitude)
	default:
		return ""
	}
}

func trimOptional(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
