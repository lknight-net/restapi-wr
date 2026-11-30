package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/controller/httprequest"
	"restapi-watermark-remove/internal/controller/httpresponse"
)

type UserService interface {
	CreateUser(ctx context.Context, username, email, password string) error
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
	var req httprequest.SignUpRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "error decode request", err)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "invalid request body", err)
		return
	}

	if err := httprequest.ValidationSignUpRequest(&req); err != nil {
		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorValidation, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "validation invalid", err)
		return
	}

}
