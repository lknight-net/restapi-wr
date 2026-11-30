package auth

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
