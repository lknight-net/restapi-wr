package server

import (
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/http/controller"
	"restapi-watermark-remove/internal/http/middleware"
	"restapi-watermark-remove/internal/jwt"
	"restapi-watermark-remove/internal/service"

	"github.com/go-chi/chi/v5"
)

func NewRouter(service *service.Service, jwtManager *jwt.Manager, log *slog.Logger) http.Handler {

	controllers := controller.NewController(service, log)

	rout := chi.NewRouter()

	//rout.Mount("/static/", http.StripPrefix(
	//	"/static/",
	//	http.FileServer(http.Dir("./data/templates")),
	//))
	//
	//rout.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/index.html")
	//})
	//
	//rout.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/login.html")
	//})
	//
	//rout.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/register.html")
	//})
	//
	//rout.HandleFunc("/history", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/history.html")
	//})
	//
	//rout.HandleFunc("/settings", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/settings.html")
	//})
	//
	//rout.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/user.html")
	//})
	//
	//rout.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/users.html")
	//})
	//
	//rout.HandleFunc("/unauthorized", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/unauthorized.html")
	//})
	//
	//rout.HandleFunc("/user-create", func(w http.ResponseWriter, r *http.Request) {
	//	http.ServeFile(w, r, "./data/templates/user-create.html")
	//})
	//

	rout.Use(middleware.Log(log))
	rout.Route("/api", func(r chi.Router) {

		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", controllers.AuthController.SignUp)
			r.Post("/login", controllers.AuthController.Login)
			r.Post("/refresh", controllers.AuthController.Refresh)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(jwtManager, log))
		})

	})

	return rout
}
