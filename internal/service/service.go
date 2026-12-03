package service

import (
	"log/slog"
	"restapi-watermark-remove/internal/jwt"
	"restapi-watermark-remove/internal/repository"
	"restapi-watermark-remove/internal/service/user"
)

type Service struct {
	UserService *user.User
}

func NewService(repository *repository.Repository, salt string, jwtManager *jwt.Manager, log *slog.Logger) *Service {
	return &Service{
		UserService: user.NewUserService(repository.UserRepository, repository.TokenRepository, salt, jwtManager, log),
	}
}
