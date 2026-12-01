package user

import (
	"context"
	"log/slog"
	"restapi-watermark-remove/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func (u *User) CreateUser(ctx context.Context, user *model.User) (int, error) {
	query := `INSERT INTO users (name, password_hash, email, created_at) VALUES ($, $, $, $) RETURNING id`

	var userID int
	err := u.pool.QueryRow(ctx, query, user.Name, user.Password, user.Email, user.CreatedAt).Scan(&userID)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to create user", "error", err)
	}

	return userID, nil
}

func NewUserRepository(pool *pgxpool.Pool, log *slog.Logger) *User {
	return &User{pool: pool, log: log}
}
