package auth

import (
	"log/slog"
	"net/http"
)

type UserService interface {
	CreateUser()
}

type Auth struct {
	UserService UserService

	log *slog.Logger
}

func NewAuthController(service UserService, log *slog.Logger) *Auth {
	return &Auth{
		UserService: service,
		log:         log,
	}
}

func (a *Auth) SignUp(w http.ResponseWriter, r *http.Request) {

}
