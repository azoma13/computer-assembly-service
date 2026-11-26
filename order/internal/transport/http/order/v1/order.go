package order

import (
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase/order"
	"github.com/rs/zerolog"
)

// TODO: Централизовать обработку ошибок и логгирование в middleware, чтобы избежать дублирования кода в каждом обработчике. Swagger документация должна быть обновлена, чтобы отражать возможные ошибки и их коды состояния HTTP.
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
