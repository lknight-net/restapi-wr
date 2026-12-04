package user

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"restapi-watermark-remove/internal/jwt"
	"restapi-watermark-remove/internal/model"
	tokenErrorRepos "restapi-watermark-remove/internal/repository/token"
	userErrorRepos "restapi-watermark-remove/internal/repository/user"
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (int, error)
	GetUserByEmailAndPassword(ctx context.Context, email string, password string) (*model.User, error)
	GetUserByUsernameAndPassword(ctx context.Context, username string, password string) (*model.User, error)
}

type TokenRepository interface {
	CreateRefreshToken(ctx context.Context, refreshToken *model.RefreshToken) (int, error)
	GetRefreshTokenBySessionUUIDAndUserID(ctx context.Context, userID int, sessionUUID string) (*model.RefreshToken, error)
	UpdateActualRefreshTokenState(ctx context.Context, userID int) error
}

type User struct {
	UserRepository  UserRepository
	TokenRepository TokenRepository

	jwtManager *jwt.Manager
	salt       string
	log        *slog.Logger
}

func (u *User) Refresh(ctx context.Context, accessToken string) (string, string, error) {
	claims, err := u.jwtManager.ParseAccessTokenForRefresh(accessToken)
	if err != nil {
		u.log.ErrorContext(ctx, "error parsing access token without claims")
		return "", "", err
	}

	refreshToken, err := u.TokenRepository.GetRefreshTokenBySessionUUIDAndUserID(ctx, claims.UserID, claims.SessionUUID)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to get refresh token", "user_id", claims.UserID, "session_uuid", claims.SessionUUID, "error", err)
		return "", "", err
	}

	if time.Now().After(refreshToken.ExpiredAt) {
		return "", "", ErrRefreshTokenExpired
	}

	sessionUUID := uuid.NewString()
	iot := time.Now()
	aToken, err := u.jwtManager.GenerateAccessToken(claims.UserID, sessionUUID, iot)
	if err != nil {
		u.log.ErrorContext(ctx, "error generate access token", "user_id", claims.UserID, "session_uuid", sessionUUID, "iot", iot, "error", err)
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}
	rToken, err := u.jwtManager.GenerateRefreshToken(claims.UserID, sessionUUID, iot)
	if err != nil {
		u.log.ErrorContext(ctx, "error generate refresh token", "user_id", claims.UserID, "session_uuid", sessionUUID, "iot", iot, "error", err)
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	createRefreshToken := &model.RefreshToken{
		UserID:      claims.UserID,
		Value:       rToken,
		SessionUUID: sessionUUID,
		IssuedAt:    iot,
		ExpiredAt:   iot.Add(u.jwtManager.RefreshExpiredAt),
		State:       model.RefreshTokenStateOn,
	}

	//todo: изменить все на транзакцию
	err = u.TokenRepository.UpdateActualRefreshTokenState(ctx, claims.UserID)
	if err != nil && !errors.Is(err, tokenErrorRepos.ErrTokenNotFound) {
		u.log.ErrorContext(ctx, "failed to update actual refresh token", "error", err)
		return "", "", fmt.Errorf("failed to update actual refresh token: %w", err)
	}

	id, err := u.TokenRepository.CreateRefreshToken(ctx, createRefreshToken)
	if err != nil {
		u.log.ErrorContext(ctx, "error creating refresh token", "valueRefresh", refreshToken, "session_uuid", sessionUUID, "error", err)
		return "", "", err
	}
	if id < 1 {
		u.log.ErrorContext(ctx, "error creating refresh token", "valueRefresh", refreshToken, "session_uuid", sessionUUID, "error", err)
		return "", "", fmt.Errorf("unknown error id:%d", id)
	}

	return aToken, rToken, nil

}

func (u *User) LoginUser(ctx context.Context, username, email, password string) (string, string, error) {
	//u.log.InfoContext(ctx, "login user:", username, email, password)

	hPass, err := generateHash(password, u.salt)
	if err != nil {
		u.log.ErrorContext(ctx, "error generating password", "username", username, "email", email, "password", password, "salt", u.salt, "error", err)
		return "", "", fmt.Errorf("generateHash: %w", err)
	}

	var userGet *model.User
	if username != "" {
		user, err := u.UserRepository.GetUserByUsernameAndPassword(ctx, username, hPass)
		if err != nil {
			if errors.Is(err, userErrorRepos.ErrUserNotFound) {
				return "", "", ErrUserNotFound
			}
			u.log.ErrorContext(ctx, "error get user by username", "username", username, "error", err)
			return "", "", err
		}
		userGet = user
	} else if email != "" {
		user, err := u.UserRepository.GetUserByEmailAndPassword(ctx, email, hPass)
		if err != nil {
			if errors.Is(err, userErrorRepos.ErrUserNotFound) {
				return "", "", ErrUserNotFound
			}
			u.log.ErrorContext(ctx, "error get user by email", "email", email, "error", err)
			return "", "", err
		}
		userGet = user
	} else {
		return "", "", fmt.Errorf("username or email is required")
	}

	u.log.InfoContext(ctx, "user:", userGet)
	if userGet.IsEmailConfirmation == false {
		return "", "", fmt.Errorf("email is not confirmed")
	}

	sessionUUID := uuid.NewString()
	iot := time.Now()
	accessToken, err := u.jwtManager.GenerateAccessToken(userGet.ID, sessionUUID, iot)
	if err != nil {
		u.log.ErrorContext(ctx, "error generate access token", "user_id", userGet.ID, "session_uuid", sessionUUID, "iot", iot, "error", err)
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}
	refreshToken, err := u.jwtManager.GenerateRefreshToken(userGet.ID, sessionUUID, iot)
	if err != nil {
		u.log.ErrorContext(ctx, "error generate refresh token", "user_id", userGet.ID, "session_uuid", sessionUUID, "iot", iot, "error", err)
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	createRefreshToken := &model.RefreshToken{
		UserID:      userGet.ID,
		Value:       refreshToken,
		SessionUUID: sessionUUID,
		IssuedAt:    iot,
		ExpiredAt:   iot.Add(u.jwtManager.RefreshExpiredAt),
		State:       model.RefreshTokenStateOn,
	}

	//todo: изменить все на транзакцию
	err = u.TokenRepository.UpdateActualRefreshTokenState(ctx, userGet.ID)
	if err != nil && !errors.Is(err, tokenErrorRepos.ErrTokenNotFound) {
		u.log.ErrorContext(ctx, "failed to update actual refresh token", "error", err)
		return "", "", fmt.Errorf("failed to update actual refresh token: %w", err)
	}

	id, err := u.TokenRepository.CreateRefreshToken(ctx, createRefreshToken)
	if err != nil {
		u.log.ErrorContext(ctx, "error creating refresh token", "valueRefresh", refreshToken, "session_uuid", sessionUUID, "error", err)
		return "", "", err
	}
	if id < 1 {
		u.log.ErrorContext(ctx, "error creating refresh token", "valueRefresh", refreshToken, "session_uuid", sessionUUID, "error", err)
		return "", "", fmt.Errorf("unknown error id:%d", id)
	}

	return accessToken, refreshToken, nil
}

func (u *User) CreateUser(ctx context.Context, username string, email string, password string) error {

	hPass, err := generateHash(password, u.salt)
	if err != nil {
		u.log.ErrorContext(ctx, "error generating password", "username", username, "email", email, "password", password, "salt", u.salt, "error", err)
		return fmt.Errorf("create user: %w", err)
	}

	user := &model.User{
		Name:      &username,
		Password:  hPass,
		Email:     email,
		CreatedAt: time.Now(),
	}

	id, err := u.UserRepository.CreateUser(ctx, user)
	if err != nil {
		u.log.ErrorContext(ctx, "error creating user", "username", username, "email", email, "error", err)
		return err
	}

	if id < 1 {
		u.log.ErrorContext(ctx, "error creating user", "username", username, "email", email, "user_id", id, "error", err)
		return fmt.Errorf("unknown error id:%d", id)
	}

	u.log.InfoContext(ctx, "created user", "username", username, "email", email, "user_id", id)
	return nil

	//todo: add email confirmation service and logic
}

func generateHash(password, salt string) (string, error) {
	h := sha256.New()
	_, err := h.Write([]byte(password))
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}
	return fmt.Sprintf("%x", h.Sum([]byte(salt))), nil
}

func NewUserService(userRepository UserRepository, tokenRepository TokenRepository, salt string, jwtManager *jwt.Manager, log *slog.Logger) *User {
	return &User{
		UserRepository:  userRepository,
		TokenRepository: tokenRepository,
		jwtManager:      jwtManager,
		salt:            salt,
		log:             log,
	}
}
