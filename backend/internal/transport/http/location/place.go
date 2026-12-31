package httplocation

import "niverwizard/internal/domain/event"

type Place struct {
	Name        string   `json:"name" validate:"required,gte=3,lte=128"`
	Address     *Address `json:"address" validate:"required"`
	Latitude    *float64 `json:"latitude,omitempty" validate:"required_with=Longitude,omitnil"`
	Longitude   *float64 `json:"longitude,omitempty" validate:"required_with=Latitude,omitnil"`
	IsSensitive *bool    `json:"is_sensitive,omitempty" validate:"required"`
}

func (p *Place) ToDomain() *event.Location {
	if p == nil {
		return nil
	}

	var addr *event.Address
	if p.Address != nil {
		addr = p.Address.ToDomain()
	}

	return &event.Location{
		Name:        p.Name,
		IsSensitive: p.IsSensitive != nil && *p.IsSensitive,
		Address:     addr,
		Latitude:    p.Latitude,
		Longitude:   p.Longitude,
	}
}

func FromPlaceDomain(l *event.Location) *Place {
	if l == nil {
		return nil
	}

	return &Place{
		Name:        l.Name,
		IsSensitive: &l.IsSensitive,
		Address:     FromAddressDomain(l.Address),
		Latitude:    l.Latitude,
		Longitude:   l.Longitude,
	}
}
