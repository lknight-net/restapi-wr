package auth

import (
	"encoding/json"
	"errors"
	"io"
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
	var req SignUpRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
}
