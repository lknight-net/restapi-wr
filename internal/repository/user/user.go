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

func (u *User) GetUserByEmailAndPassword(ctx context.Context, email string, password string) (*model.User, error) {
	query := `SELECT id, name, email, isEmailConfirmation FROM users WHERE email = $ AND password_hash = $`

	var user model.User
	err := u.pool.QueryRow(ctx, query, email, password).Scan(&user.ID, &user.Name, &user.Email, &user.IsEmailConfirmation)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to get email user", "error", err)
	}
	return &user, nil
}

func (u *User) GetUserByUsernameAndPassword(ctx context.Context, username string, password string) (*model.User, error) {
	query := `SELECT id, name, email, isEmailConfirmation FROM users WHERE name = $ AND password_hash = $`

	var user model.User
	err := u.pool.QueryRow(ctx, query, username, password).Scan(&user.ID, &user.Name, &user.Email, &user.IsEmailConfirmation)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to get username user", "error", err)
	}
	return &user, nil
}

func (u *User) CreateUser(ctx context.Context, user *model.User) (int, error) {
	query := `INSERT INTO users (name, password_hash, email) VALUES ($, $, $) RETURNING id`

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
