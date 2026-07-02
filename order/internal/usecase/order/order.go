package order

import (
	"github.com/rs/zerolog"

	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	payment "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/payment/v1"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
)

type OrderUseCase struct {
	logger          *zerolog.Logger
	paymentClient   *payment.PaymentClient
	componentClient *component.ComponentClient
	orderRepo       orderDomain.OrderRepository
	paymentRepo     orderDomain.PaymentRepository
}

func NewOrderUseCase(logger *zerolog.Logger, repos postgres.Repository, paymentClient *payment.PaymentClient, componentClient *component.ComponentClient) *OrderUseCase {
	return &OrderUseCase{
		logger:          logger,
		paymentClient:   paymentClient,
		componentClient: componentClient,
		orderRepo:       repos.Order,
		paymentRepo: repos.Payment,
	}
}
