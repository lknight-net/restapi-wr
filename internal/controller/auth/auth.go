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
	LoginUser(ctx context.Context, username, email, password string) (string, string, error)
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
	//todo: fix status code and error code response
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

	err := a.UserService.CreateUser(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {

		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed create user", err)
		return
	}

	err = httpresponse.WriteData(w, http.StatusCreated, httpresponse.NewDataResponse("user created"))
	if err != nil {
		err := httpresponse.WriteError(w, http.StatusInternalServerError, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed created response OK", err)
		return
	}
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	//todo: fix status code and error code response

	var req httprequest.LoginRequest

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

	if err := httprequest.ValidationLoginRequest(&req); err != nil {
		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorValidation, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "validation invalid", err)
		return
	}

	accessToken, refreshToken, err := a.UserService.LoginUser(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		err := httpresponse.WriteError(w, http.StatusBadRequest, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed login user", err)
		return
	}

	tokens := &httpresponse.TokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	err = httpresponse.WriteData(w, http.StatusOK, httpresponse.NewDataResponse(tokens))
	if err != nil {
		err := httpresponse.WriteError(w, http.StatusInternalServerError, httpresponse.NewDataErrorResponse(httpresponse.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed created response OK", err)
		return
	}
}
