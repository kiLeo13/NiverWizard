package httpuser

import (
	"niverwizard/internal/domain/user"
)

type UserResponse struct {
	ID          int64  `json:"id"`
	Bio         string `json:"bio"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func fromDomain(u *user.User) *UserResponse {
	return &UserResponse{
		ID:          u.ID,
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
		users[i] = fromDomain(u)
	}

	return &SearchUserResponse{
		Users:   users,
		HasMore: res.HasMore,
	}
}
