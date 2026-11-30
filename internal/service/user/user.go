package user

import "log/slog"

type UserRepository interface {
	//CreateUser()
}

type User struct {
	UserRepository UserRepository

	log *slog.Logger
}

func NewUserService(repository UserRepository, log *slog.Logger) *User {
	return &User{repository, log}
}
