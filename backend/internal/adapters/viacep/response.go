package viacep

import (
	"fmt"
	"niverwizard/internal/domain/postalcode"
	"strings"
)

type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "true", `"true"`:
		*b = true
	case "false", `"false"`, "null":
		*b = false
	default:
		return fmt.Errorf("unexpected bool value: %s", string(data))
	}
	return nil
}

type detailsResponse struct {
	ZIPCode      string `json:"cep"`
	Street       string `json:"logradouro"`
	Neighborhood string `json:"bairro"`
	City         string `json:"localidade"`
	State        string `json:"estado"`
	Complement   string `json:"complemento"`

	// ViaCEP inconsistently returns either "true" (string) or true (bool) on missing CEPs
	Error flexBool `json:"erro"`
}

func (a *detailsResponse) toDomain() *postalcode.Details {
	if a.Error {
		return nil // should have been already handled
	}

	zipCode := strings.ReplaceAll(a.ZIPCode, "-", "")
	return &postalcode.Details{
		ZIPCode:      zipCode,
		Street:       a.Street,
		Neighborhood: a.Neighborhood,
		City:         a.City,
		State:        a.State,
		Complement:   a.Complement,
	}
}
