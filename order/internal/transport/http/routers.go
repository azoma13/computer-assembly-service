package api

import (
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
)

func NewRouter(logger *zerolog.Logger, repos *postgres.Repository, useCase *usecase.UseCase, router *chi.Mux, handler *Handler) {

}