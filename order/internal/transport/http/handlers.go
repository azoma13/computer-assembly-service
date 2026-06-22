package api

import (
	component "github.com/azoma13/computer-assembly-service/order/internal/transport/http/component/v1"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/rs/zerolog"
)

type Handler struct {
	component *component.ComponentHandler
}

func NewHandler(
	logger *zerolog.Logger, 
	useCase *usecase.UseCase,
) *Handler {
	return &Handler{
		component: component.NewComponentHandler(logger, useCase),
	}
}