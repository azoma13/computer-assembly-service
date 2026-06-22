package usecase

import (
	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
	componentUseCase "github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	"github.com/rs/zerolog"
)

type UseCase struct {
	Component *componentUseCase.UseCaseComponent

}

func NewUseCase(logger *zerolog.Logger, repos *postgres.Repository, componentClient *component.ComponentClient) *UseCase {
	return &UseCase{
		Component: componentUseCase.NewUseCaseComponent(logger, componentClient),
	}
}