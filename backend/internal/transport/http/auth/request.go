package httpauth

type CreateAuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
