package repository

import (
	"database/sql"
	"log/slog"
	"restapi-watermark-remove/internal/repository/user"
)

type Repository struct {
	UserRepository *user.User
}

func NewRepository(db *sql.DB, log *slog.Logger) *Repository {
	return &Repository{
		UserRepository: user.NewUserRepository(db, log),
	}
}
