package order

import (
	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	payment "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/payment/v1"
	"github.com/rs/zerolog"
)

type OrderUseCase struct {
	logger          *zerolog.Logger
	paymentClient   *payment.PaymentClient
	componentClient *component.ComponentClient
}

func NewOrderUseCase(logger *zerolog.Logger, paymentClient *payment.PaymentClient, componentClient *component.ComponentClient) *OrderUseCase {
	return &OrderUseCase{
		logger:          logger,
		paymentClient:   paymentClient,
		componentClient: componentClient,
	}
}
