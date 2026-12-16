package httpevent

import "niverwizard/internal/domain/event"

type Address struct {
	City    string `json:"city" validate:"required,gte=3,lte=50"`
	State   string `json:"state" validate:"required,gte=3,lte=50"`
	Street  string `json:"street" validate:"required,gte=3,lte=50"`
	Number  string `json:"number" validate:"required,gte=1,lte=10"`
	ZipCode string `json:"zip_code" validate:"required,len=8"`
}

func (a *Address) toDomain() *event.Address {
	return &event.Address{
		City:    a.City,
		State:   a.State,
		Street:  a.Street,
		Number:  a.Number,
		ZipCode: a.ZipCode,
	}
}

func fromAddressDomain(a *event.Address) *Address {
	if a == nil {
		return nil
	}

	return &Address{
		City:    a.City,
		State:   a.State,
		Street:  a.Street,
		Number:  a.Number,
		ZipCode: a.ZipCode,
	}
}
