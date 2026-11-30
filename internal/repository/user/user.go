package user

import (
	"database/sql"
	"log/slog"
)

type User struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUserRepository(db *sql.DB, log *slog.Logger) *User {
	return &User{db: db, log: log}
}
