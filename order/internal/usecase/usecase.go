package usecase

import (
	componentGRPC "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
	componentUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	orderUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/order"
	"github.com/rs/zerolog"
)

type UseCase struct {
	Component *componentUseCase.ComponentUseCase
	Order     *orderUseCase.OrderUseCase
}

func NewUseCase(logger *zerolog.Logger, repos *postgres.Repository, componentClient *componentGRPC.ComponentClient) *UseCase {
	return &UseCase{
		Component: componentUseCase.NewComponentUseCase(logger, componentClient),
	}
}
