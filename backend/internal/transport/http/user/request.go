package httpuser

import (
	"niverwizard/internal/domain/user"
	"niverwizard/internal/optional"
	"time"
)

type CreateUserRequest struct {
	Username    string `json:"username" validate:"required,username"`
	DisplayName string `json:"display_name" validate:"required,gte=2,lte=64"`
	Password    string `json:"password" validate:"required,password"`
}

func (c *CreateUserRequest) toDomain() *user.CreateParams {
	return &user.CreateParams{
		Username:    c.Username,
		DisplayName: c.DisplayName,
		Password:    c.Password,
	}
}

type UpdateMeRequest struct {
	Bio         optional.Value[string] `json:"bio" validate:"notnil,omitnil,lte=200"`
	Username    optional.Value[string] `json:"username" validate:"notnil,omitnil,username"`
	DisplayName optional.Value[string] `json:"display_name" validate:"notnil,omitnil,gte=2,lte=64"`
}

func (c *UpdateMeRequest) UmarshalJSON(data []byte) error {
	var decoded UpdateMeRequest
	if err := optional.UnmarshalObject(data,
		optional.Field("bio", &decoded.Bio),
		optional.Field("username", &decoded.Username),
		optional.Field("display_name", &decoded.DisplayName),
	); err != nil {
		return err
	}
	*c = decoded
	return nil
}

func (c *UpdateMeRequest) toDomain() *user.UpdateParams {
	return &user.UpdateParams{
		Bio:         c.Bio,
		Username:    c.Username,
		DisplayName: c.DisplayName,
	}
}

type SearchUserRequest struct {
	Query   string `query:"q" validate:"omitempty,gte=2,lte=50"`
	Limit   int    `query:"limit" validate:"omitempty,gte=1,lte=100"`
	AfterID int64  `query:"after" validate:"omitempty,gte=0"`
}

func (c *SearchUserRequest) toDomain() *user.SearchParams {
	return &user.SearchParams{
		Query:   c.Query,
		Limit:   c.Limit,
		AfterID: c.AfterID,
	}
}

type GetUserRequest struct {
	UserID int64 `param:"id" validate:"required,gte=0"`
}

func toIsoTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
