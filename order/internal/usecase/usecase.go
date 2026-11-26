package usecase

import (
	"github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/rs/zerolog"

	componentUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	orderUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/order"
)

type UseCase struct {
	Component *componentUseCase.ComponentUseCase
	Order     *orderUseCase.OrderUseCase
}

func NewUseCase(logger *zerolog.Logger, orders order.OrderRepository, payments order.PaymentRepository, paymentClient orderUseCase.PaymentClient, componentClient componentUseCase.Client) *UseCase {
	return &UseCase{
		Component: componentUseCase.NewComponentUseCase(logger, componentClient),
		Order:     orderUseCase.NewOrderUseCase(logger, orders, payments, paymentClient, componentClient),
	}
}
