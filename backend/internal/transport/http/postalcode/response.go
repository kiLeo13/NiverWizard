package httppostalcode

import "niverwizard/internal/domain/postalcode"

type detailsResponse struct {
	ZIPCode      string `json:"zip_code"`
	Street       string `json:"street"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
	Complement   string `json:"complement"`
}

func fromDomain(d *postalcode.Details) *detailsResponse {
	return &detailsResponse{
		ZIPCode:      d.ZIPCode,
		Street:       d.Street,
		Neighborhood: d.Neighborhood,
		City:         d.City,
		State:        d.State,
		Complement:   d.Complement,
	}
}
