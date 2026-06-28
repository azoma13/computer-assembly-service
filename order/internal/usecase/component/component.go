package component

import (
	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	"github.com/rs/zerolog"
)

type ComponentUseCase struct {
	logger          *zerolog.Logger
	componentClient *component.ComponentClient
}

func NewComponentUseCase(logger *zerolog.Logger, componentClient *component.ComponentClient) *ComponentUseCase {
	return &ComponentUseCase{
		logger:          logger,
		componentClient: componentClient,
	}
}
