package httplocation

import "niverwizard/internal/domain/event"

type Address struct {
	City         string `json:"city" validate:"required,gte=2,lte=100"`
	State        string `json:"state" validate:"required,gte=2,lte=64"`
	Street       string `json:"street" validate:"required,gte=3,lte=128"`
	Neighborhood string `json:"neighborhood" validate:"required,gte=2,lte=128"`
	Number       string `json:"number" validate:"required,gte=1,lte=10"`
	ZipCode      string `json:"zip_code" validate:"required,len=8"`
}

func (a *Address) ToDomain() *event.Address {
	return &event.Address{
		City:         a.City,
		State:        a.State,
		Street:       a.Street,
		Neighborhood: a.Neighborhood,
		Number:       a.Number,
		ZipCode:      a.ZipCode,
	}
}

func FromAddressDomain(a *event.Address) *Address {
	if a == nil {
		return nil
	}

	return &Address{
		City:         a.City,
		State:        a.State,
		Street:       a.Street,
		Neighborhood: a.Neighborhood,
		Number:       a.Number,
		ZipCode:      a.ZipCode,
	}
}
