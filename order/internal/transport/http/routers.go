package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(logger *zerolog.Logger, r *chi.Mux, handler *Handler, addr string) {
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.URLFormat)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{
			http.MethodHead,
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		Debug:            true,
	}))

	// swagger docs
	r.Get("/swagger/*",
		httpSwagger.Handler(
			httpSwagger.URL(addr+"/swagger/doc.json"),
		))

	r.Get("/api/v1/components/{id}", handler.component.ByID())
	r.Post("/api/v1/components/create", handler.component.Create())
	r.Delete("/api/v1/components/{id}", handler.component.Delete())
	r.Get("/api/v1/components", handler.component.List())
	r.Patch("/api/v1/components/{id} ", handler.component.Update())
}
