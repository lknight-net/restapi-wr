package controller

import (
	"log/slog"
	"restapi-watermark-remove/internal/http/controller/auth"
	"restapi-watermark-remove/internal/service"
)

type Controller struct {
	AuthController *auth.Auth
}

func NewController(service *service.Service, log *slog.Logger) *Controller {
	return &Controller{AuthController: auth.NewAuthController(service.UserService, log)}
}
