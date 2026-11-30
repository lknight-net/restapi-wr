package user

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"restapi-watermark-remove/internal/model"
	"time"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (int, error)
}

type User struct {
	UserRepository UserRepository

	salt string
	log  *slog.Logger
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
}

func generateHash(password, salt string) (string, error) {
	h := sha256.New()
	_, err := h.Write([]byte(password))
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}
	return fmt.Sprintf("%x", h.Sum([]byte(salt))), nil
}

func NewUserService(repository UserRepository, salt string, log *slog.Logger) *User {
	return &User{
		UserRepository: repository,
		salt:           salt,
		log:            log,
	}
}
