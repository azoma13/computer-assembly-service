package api

import (
	"github.com/rs/zerolog"

	component "github.com/azoma13/computer-assembly-service/order/internal/transport/http/component/v1"
	order "github.com/azoma13/computer-assembly-service/order/internal/transport/http/order/v1"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
)

type Handler struct {
	component *component.ComponentHandler
	order     *order.OrderHandler
}

func NewHandler(
	logger *zerolog.Logger,
	useCase *usecase.UseCase,
) *Handler {
	return &Handler{
		component: component.NewComponentHandler(logger, useCase),
		order:     order.NewOrderHandler(logger, useCase),
	}
}
