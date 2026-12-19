package httpuser

import (
	"niverwizard/internal/domain/user"
	"strconv"
)

type UserResponse struct {
	ID          string `json:"id"`
	Bio         string `json:"bio"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func FromDomain(u *user.User) *UserResponse {
	return &UserResponse{
		ID:          strconv.FormatInt(u.ID, 10),
		Bio:         u.Bio,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		CreatedAt:   toIsoTimestamp(u.CreatedAt),
		UpdatedAt:   toIsoTimestamp(u.UpdatedAt),
	}
}

type SearchUserResponse struct {
	Users   []*UserResponse `json:"users"`
	HasMore bool            `json:"has_more"`
}

func fromSearchDomain(res *user.SearchResult) *SearchUserResponse {
	users := make([]*UserResponse, len(res.Users))
	for i, u := range res.Users {
		users[i] = FromDomain(u)
	}

	return &SearchUserResponse{
		Users:   users,
		HasMore: res.HasMore,
	}
}
