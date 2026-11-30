package service

import (
	"log/slog"
	"restapi-watermark-remove/internal/repository"
	"restapi-watermark-remove/internal/service/user"
)

type Service struct {
	UserService *user.User
}

func NewService(repository *repository.Repository, salt string, log *slog.Logger) *Service {
	return &Service{
		UserService: user.NewUserService(repository.UserRepository, salt, log),
	}
}
