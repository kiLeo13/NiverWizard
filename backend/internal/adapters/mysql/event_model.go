package mysql

import (
	"bytes"
	"encoding/json"
	"fmt"
	"niverwizard/internal/domain/event"
	"niverwizard/internal/richtext"
	"time"

	"gorm.io/datatypes"
)

type eventModel struct {
	ID              int64          `gorm:"column:id;primary_key"`
	OwnerID         int64          `gorm:"column:owner_id"`
	Slug            string         `gorm:"column:slug"`
	Name            string         `gorm:"column:name"`
	Overview        datatypes.JSON `gorm:"column:overview"`
	PlaylistURL     *string        `gorm:"column:playlist_url"`
	IsDraft         bool           `gorm:"column:is_draft"`
	MaxStorageBytes int64          `gorm:"column:max_storage_bytes"`
	AllowsUploads   bool           `gorm:"column:allows_uploads"`
	StartsAt        int64          `gorm:"column:starts_at"`
	CreatedAt       int64          `gorm:"column:created_at"`
	UpdatedAt       int64          `gorm:"column:updated_at"`

	Location *eventLocationModel `gorm:"foreignKey:EventID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (*eventModel) TableName() string {
	return "events"
}

func (e *eventModel) toDomain() (*event.Event, error) {
	var overview *richtext.Document
	trimmed := bytes.TrimSpace(e.Overview)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, &overview); err != nil {
			return nil, fmt.Errorf("unmarshal event overview: %w", err)
		}
	}

	var loc *event.Location
	if e.Location != nil {
		loc = e.Location.toDomain()
	}

	return &event.Event{
		ID:              e.ID,
		OwnerID:         e.OwnerID,
		Slug:            e.Slug,
		Name:            e.Name,
		Overview:        overview,
		PlaylistURL:     e.PlaylistURL,
		IsDraft:         &e.IsDraft,
		MaxStorageBytes: &e.MaxStorageBytes,
		AllowsUploads:   e.AllowsUploads,
		StartsAt:        time.UnixMilli(e.StartsAt),
		CreatedAt:       time.UnixMilli(e.CreatedAt),
		UpdatedAt:       time.UnixMilli(e.UpdatedAt),

		Location: loc,
	}, nil
}

func fromEventDomain(ev *event.Event) (*eventModel, error) {
	if ev == nil {
		return nil, errNilEventProvided // what
	}

	var overview datatypes.JSON
	if ev.Overview != nil {
		raw, err := json.Marshal(ev.Overview)
		if err != nil {
			return nil, fmt.Errorf("marshal event overview: %w", err)
		}
		overview = raw
	}

	draft := false
	if ev.IsDraft != nil {
		draft = *ev.IsDraft
	}

	var maxStorage int64
	if ev.MaxStorageBytes != nil {
		maxStorage = *ev.MaxStorageBytes
	}

	return &eventModel{
		ID:              ev.ID,
		OwnerID:         ev.OwnerID,
		Slug:            ev.Slug,
		Name:            ev.Name,
		Overview:        overview,
		PlaylistURL:     ev.PlaylistURL,
		IsDraft:         draft,
		MaxStorageBytes: maxStorage,
		AllowsUploads:   ev.AllowsUploads,
		StartsAt:        ev.StartsAt.UTC().UnixMilli(),
		CreatedAt:       ev.CreatedAt.UTC().UnixMilli(),
		UpdatedAt:       ev.UpdatedAt.UTC().UnixMilli(),

		Location: fromEventLocationDomain(ev),
	}, nil
}

type eventLocationModel struct {
	ID           int      `gorm:"column:id;primary_key"`
	EventID      int64    `gorm:"column:event_id"`
	Name         string   `gorm:"column:name"`
	IsSensitive  bool     `gorm:"column:is_sensitive"`
	Latitude     *float64 `gorm:"column:latitude"`
	Longitude    *float64 `gorm:"column:longitude"`
	City         string   `gorm:"column:city"`
	State        string   `gorm:"column:state"`
	Street       string   `gorm:"column:street"`
	Neighborhood string   `gorm:"column:neighborhood"`
	Number       string   `gorm:"column:number"`
	ZipCode      string   `gorm:"column:zip_code"`
}

func (*eventLocationModel) TableName() string {
	return "event_locations"
}

func (l *eventLocationModel) toDomain() *event.Location {
	return &event.Location{
		Name:        l.Name,
		IsSensitive: &l.IsSensitive,
		Latitude:    l.Latitude,
		Longitude:   l.Longitude,
		Address: &event.Address{
			City:         l.City,
			State:        l.State,
			Street:       l.Street,
			Neighborhood: l.Neighborhood,
			Number:       l.Number,
			ZipCode:      l.ZipCode,
		},
	}
}

func fromEventLocationDomain(ev *event.Event) *eventLocationModel {
	if ev == nil || ev.Location == nil || ev.Location.Address == nil {
		return nil
	}

	loc := ev.Location
	sensitive := false
	if loc.IsSensitive != nil && *loc.IsSensitive {
		sensitive = true
	}

	return &eventLocationModel{
		EventID:      ev.ID,
		Name:         loc.Name,
		IsSensitive:  sensitive,
		Latitude:     loc.Latitude,
		Longitude:    loc.Longitude,
		City:         ev.Location.Address.City,
		State:        ev.Location.Address.State,
		Street:       ev.Location.Address.Street,
		Neighborhood: ev.Location.Address.Neighborhood,
		Number:       ev.Location.Address.Number,
		ZipCode:      ev.Location.Address.ZipCode,
	}
}

type eventAttachmentModel struct {
	EventID      int64 `gorm:"column:event_id;primary_key"`
	AttachmentID int64 `gorm:"column:attachment_id;primary_key"`
	CreatedAt    int64 `gorm:"column:created_at"`
}

func (*eventAttachmentModel) TableName() string {
	return "event_attachments"
}
