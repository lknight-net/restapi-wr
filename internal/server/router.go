package server

import (
	"log"
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/controller"
	"restapi-watermark-remove/internal/service"

	"github.com/go-chi/chi/v5"
)

func NewRouter(service service.Service, log *slog.Logger) http.Handler {

	controllers := controller.NewController(service, log)

	rout := chi.NewRouter()

	rout.Route("/auth", func(r chi.Router) {
		rout.Post("/signup", controllers.AuthController.SignUp)

	})
	return rout
}
