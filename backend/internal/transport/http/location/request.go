package httplocation

type SearchPlaceRequest struct {
	Query string `query:"q" validate:"required,gte=2,lte=50"`
	Limit int    `query:"limit" validate:"omitempty,gte=1,lte=20"`
}
