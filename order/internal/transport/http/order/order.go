package order

import (
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase/order"
	"github.com/rs/zerolog"
)

type OrderHandler struct {
	logger *zerolog.Logger
	order  *order.OrderUseCase
}

func NewOrderHandler(logger *zerolog.Logger, useCase *usecase.UseCase) *OrderHandler {
	return &OrderHandler{
		logger: logger,
		order:  useCase.Order,
	}
}
