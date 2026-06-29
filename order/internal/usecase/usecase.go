package usecase

import (
	"github.com/rs/zerolog"

	componentGRPC "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	paymentGRPC "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/payment/v1"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
	componentUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	orderUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/order"
)

type UseCase struct {
	Component *componentUseCase.ComponentUseCase
	Order     *orderUseCase.OrderUseCase
}

func NewUseCase(logger *zerolog.Logger, repos *postgres.Repository, paymentClient *paymentGRPC.PaymentClient, componentClient *componentGRPC.ComponentClient) *UseCase {
	return &UseCase{
		Component: componentUseCase.NewComponentUseCase(logger, componentClient),
		Order:     orderUseCase.NewOrderUseCase(logger, *repos, paymentClient, componentClient),
	}
}
