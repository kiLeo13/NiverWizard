package httpevent

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"niverwizard/internal/domain/event"
	"niverwizard/internal/richtext"
	httplocation "niverwizard/internal/transport/http/location"
)

const overviewMaxChars = 12_000

type patchField[T any] struct {
	Present bool
	Value   *T
}

func (f *patchField[T]) UnmarshalJSON(data []byte) error {
	f.Present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		f.Value = nil
		return nil
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	f.Value = &value
	return nil
}

type EventUpdateRequest struct {
	EventID     int64                          `param:"event_id" validate:"required"`
	Slug        patchField[string]             `json:"slug"`
	Name        patchField[string]             `json:"name"`
	IsDraft     patchField[bool]               `json:"is_draft"`
	PlaylistURL patchField[string]             `json:"playlist_url"`
	StartsAt    patchField[string]             `json:"starts_at"`
	Location    patchField[httplocation.Place] `json:"location"`
	Overview    patchField[richtext.Document]  `json:"overview"`
}

func (r *EventUpdateRequest) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return &json.UnmarshalTypeError{Value: "null", Type: reflect.TypeOf(fields)}
	}
	decoded := EventUpdateRequest{EventID: r.EventID}
	patchFields := []struct {
		name   string
		target any
	}{
		{"slug", &decoded.Slug},
		{"name", &decoded.Name},
		{"is_draft", &decoded.IsDraft},
		{"playlist_url", &decoded.PlaylistURL},
		{"starts_at", &decoded.StartsAt},
		{"location", &decoded.Location},
		{"overview", &decoded.Overview},
	}
	for _, patchField := range patchFields {
		name, target := patchField.name, patchField.target
		raw, present := fields[name]
		if !present {
			continue
		}
		if err := json.Unmarshal(raw, target); err != nil {
			var typeErr *json.UnmarshalTypeError
			if errors.As(err, &typeErr) {
				annotated := *typeErr
				annotated.Field = name
				return &annotated
			}
			return err
		}
	}
	*r = decoded
	return nil
}

type eventUpdateValidation struct {
	EventID            int64               `param:"event_id" validate:"required"`
	Slug               string              `json:"slug" validate:"required_if=SlugPresent true,omitempty,eventslug"`
	SlugPresent        bool                `json:"-"`
	Name               string              `json:"name" validate:"required_if=NamePresent true,omitempty,gte=3,lte=64"`
	NamePresent        bool                `json:"-"`
	IsDraft            *bool               `json:"is_draft" validate:"required_if=IsDraftPresent true"`
	IsDraftPresent     bool                `json:"-"`
	PlaylistURL        string              `json:"playlist_url" validate:"required_if=PlaylistURLPresent true,omitempty,spotify_playlist"`
	PlaylistURLPresent bool                `json:"-"`
	StartsAt           string              `json:"starts_at" validate:"required_if=StartsAtPresent true,omitempty,iso8601"`
	StartsAtPresent    bool                `json:"-"`
	Location           *httplocation.Place `json:"location" validate:"omitempty"`
}

func (r *EventUpdateRequest) validationInput() eventUpdateValidation {
	return eventUpdateValidation{
		EventID: r.EventID,
		Slug:    fieldString(r.Slug), SlugPresent: r.Slug.Present,
		Name: fieldString(r.Name), NamePresent: r.Name.Present,
		IsDraft: r.IsDraft.Value, IsDraftPresent: r.IsDraft.Present,
		PlaylistURL: fieldString(r.PlaylistURL), PlaylistURLPresent: r.PlaylistURL.Present && r.PlaylistURL.Value != nil,
		StartsAt: fieldString(r.StartsAt), StartsAtPresent: r.StartsAt.Present,
		Location: r.Location.Value,
	}
}

func fieldString(field patchField[string]) string {
	if field.Value == nil {
		return ""
	}
	return *field.Value
}

func (r *EventUpdateRequest) toDomain(actorID int64) (*event.UpdateParams, error) {
	params := &event.UpdateParams{ActorID: actorID, EventID: r.EventID}
	params.Slug = event.UpdateField[string]{Set: r.Slug.Present, Value: r.Slug.Value}
	params.Name = event.UpdateField[string]{Set: r.Name.Present, Value: r.Name.Value}
	params.IsDraft = event.UpdateField[bool]{Set: r.IsDraft.Present, Value: r.IsDraft.Value}
	params.PlaylistURL = event.UpdateField[string]{Set: r.PlaylistURL.Present, Value: r.PlaylistURL.Value}
	params.Location.Set = r.Location.Present
	if r.Location.Present && r.Location.Value != nil {
		location := r.Location.Value.ToDomain()
		params.Location.Value = location
	}
	params.Overview.Set = r.Overview.Present
	if r.Overview.Present && r.Overview.Value != nil {
		if err := r.Overview.Value.Validate(richtext.Options{MaxChars: overviewMaxChars}); err != nil {
			return nil, err
		}
		params.Overview.Value = r.Overview.Value
	}
	if r.StartsAt.Present && r.StartsAt.Value != nil {
		startsAt, err := time.Parse(time.RFC3339, *r.StartsAt.Value)
		if err != nil {
			return nil, err
		}
		params.StartsAt = event.UpdateField[time.Time]{Set: true, Value: &startsAt}
	}
	return params, nil
}
