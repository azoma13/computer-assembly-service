package component

import (
	componentClient "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	"github.com/rs/zerolog"
)

type UseCaseComponent struct {
	logger *zerolog.Logger
	componentClient *componentClient.ComponentClient
}

func NewUseCaseComponent(logger *zerolog.Logger, componentClient *componentClient.ComponentClient) *UseCaseComponent {
	return &UseCaseComponent{
		logger: logger,
		componentClient: componentClient,
	}
}