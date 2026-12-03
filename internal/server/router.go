package server

import (
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/controller"
	"restapi-watermark-remove/internal/service"

	"github.com/go-chi/chi/v5"
)

func NewRouter(service *service.Service, log *slog.Logger) http.Handler {

	controllers := controller.NewController(service, log)

	rout := chi.NewRouter()

	rout.Mount("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("./data/templates")),
	))

	rout.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Info("REQUEST FOR /")
		http.ServeFile(w, r, "./data/templates/register.html")

	})

	rout.Route("/api", func(r chi.Router) {

		r.Route("/auth", func(r chi.Router) {

			r.Post("/signup", controllers.AuthController.SignUp)
			r.Post("/login", controllers.AuthController.Login)
		})

	})

	return rout
}
