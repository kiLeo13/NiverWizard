package httplocation

import (
	"niverwizard/internal/app/location"
)

func fromPostalCodeDetails(d *location.PostalCodeDetails) *Address {
	if d == nil {
		return nil
	}

	return &Address{
		ZipCode:      d.PostalCode,
		Street:       d.Street,
		Neighborhood: d.Neighborhood,
		City:         d.City,
		State:        d.State,
		Number:       "",
	}
}

func fromPlaceCandidate(p *location.PlaceCandidate) *Place {
	if p == nil {
		return nil
	}

	return &Place{
		Name:      p.Name,
		Latitude:  p.Latitude,
		Longitude: p.Longitude,
		PlaceID:   optionalString(p.ID),
		MapsCID:   optionalString(p.MapsCID),
		Address: &Address{
			City:         p.City,
			State:        p.State,
			Neighborhood: p.Neighborhood,
			Street:       p.Street,
			Number:       p.Number,
			ZipCode:      p.PostalCode,
		},
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type searchResponse struct {
	Places []*Place `json:"places"`
}

func fromSearchDomain(res []*location.PlaceCandidate) *searchResponse {
	places := make([]*Place, 0, len(res))
	for _, c := range res {
		if c != nil {
			places = append(places, fromPlaceCandidate(c))
		}
	}
	return &searchResponse{
		Places: places,
	}
}
