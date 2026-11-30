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
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// TODO: После добавления аутентификации и авторизации, ограничить доступ к эндпоинтам создания, обновления и удаления компонентов и заказов только для авторизованных пользователей.
	r.Get("/api/v1/components/{id}", handler.component.ByID())
	r.Post("/api/v1/components/create", handler.component.Create())
	r.Delete("/api/v1/components/{id}", handler.component.Delete())
	r.Get("/api/v1/components", handler.component.List())
	r.Patch("/api/v1/components/{id}", handler.component.Update())

	r.Get("/api/v1/orders", handler.order.List())
	r.Get("/api/v1/orders/{id}", handler.order.ByID())
	r.Post("/api/v1/orders/create", handler.order.Create())
	r.Delete("/api/v1/orders/{id}", handler.order.Delete())
	r.Patch("/api/v1/orders/{id}", handler.order.Update())
	r.Post("/api/v1/orders/{id}/pay_order", handler.order.PayOrder())
}
