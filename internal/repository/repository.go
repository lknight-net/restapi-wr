package repository

import (
	"log/slog"
	"restapi-watermark-remove/internal/repository/token"
	"restapi-watermark-remove/internal/repository/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	UserRepository  *user.User
	TokenRepository *token.Token
}

func NewRepository(pool *pgxpool.Pool, log *slog.Logger) *Repository {
	return &Repository{
		UserRepository:  user.NewUserRepository(pool, log),
		TokenRepository: token.NewTokenRepository(pool, log),
	}
}
