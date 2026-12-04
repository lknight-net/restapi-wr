package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/http/request"
	"restapi-watermark-remove/internal/http/response"
	"strings"
)

type UserService interface {
	CreateUser(ctx context.Context, username, email, password string) error
	LoginUser(ctx context.Context, username, email, password string) (string, string, error)
	Refresh(ctx context.Context, accessToken string) (string, string, error)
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
	var req request.SignUpRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "error decode request", err)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "invalid request body", err)
		return
	}

	if err := request.ValidationSignUpRequest(&req); err != nil {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorValidation, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "validation invalid", err)
		return
	}

	err := a.UserService.CreateUser(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {

		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed create user", err)
		return
	}

	err = response.WriteData(w, http.StatusCreated, response.NewDataResponse("user created"))
	if err != nil {
		err := response.WriteError(w, http.StatusInternalServerError, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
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

	var req request.LoginRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "error decode request", err)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, "unknown error"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "invalid request body", err)
		return
	}

	if err := request.ValidationLoginRequest(&req); err != nil {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorValidation, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "validation invalid", err)
		return
	}

	accessToken, refreshToken, err := a.UserService.LoginUser(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		err := response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed login user", err)
		return
	}

	tokens := &response.TokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	err = response.WriteData(w, http.StatusOK, response.NewDataResponse(tokens))
	if err != nil {
		err := response.WriteError(w, http.StatusInternalServerError, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed created response OK", err)
		return
	}
}

func (a *Auth) Refresh(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		err := response.WriteError(w, http.StatusUnauthorized, response.NewDataErrorResponse(response.ErrorUnauthorized, "user is not authorized"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", "error", err)
			return
		}
		a.log.ErrorContext(r.Context(), "header auth is empty")
		return
	}
	parts := strings.Fields(authHeader)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		err := response.WriteError(w, http.StatusUnauthorized, response.NewDataErrorResponse(response.ErrorUnauthorized, "user is not authorized"))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", "error", err)
		}
		a.log.ErrorContext(r.Context(), "header auth is empty")
		return
	}

	accessToken, refreshToken, err := a.UserService.Refresh(r.Context(), parts[1])
	if err != nil {
		err = response.WriteError(w, http.StatusBadRequest, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", "error", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed refresh tokens", "error", err)
		return
	}

	tokens := &response.TokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	err = response.WriteData(w, http.StatusOK, response.NewDataResponse(tokens))
	if err != nil {
		err := response.WriteError(w, http.StatusInternalServerError, response.NewDataErrorResponse(response.ErrorUnknown, err.Error()))
		if err != nil {
			a.log.ErrorContext(r.Context(), "error writing response", err)
			return
		}
		a.log.ErrorContext(r.Context(), "failed created response OK", err)
		return
	}

}
