package httplocation

import (
	"niverwizard/internal/app/location"
)

type detailsResponse struct {
	ZipCode      string `json:"zip_code"`
	Street       string `json:"street"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
	Complement   string `json:"complement"`
}

func fromDomain(d *location.PostalCodeDetails) *detailsResponse {
	return &detailsResponse{
		ZipCode:      d.PostalCode,
		Street:       d.Street,
		Neighborhood: d.Neighborhood,
		City:         d.City,
		State:        d.State,
		Complement:   d.Complement,
	}
}

type placeCandidateResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	ZipCode string `json:"zip_code"`
}

func fromPlaceDomain(p *location.PlaceCandidate) *placeCandidateResponse {
	return &placeCandidateResponse{
		ID:      p.ID,
		Name:    p.Name,
		ZipCode: p.PostalCode,
	}
}

type searchResponse struct {
	Places []*placeCandidateResponse `json:"places"`
}

func fromSearchDomain(res []*location.PlaceCandidate) *searchResponse {
	candidates := make([]*placeCandidateResponse, len(res))
	for i, c := range res {
		candidates[i] = fromPlaceDomain(c)
	}

	return &searchResponse{
		Places: candidates,
	}
}
