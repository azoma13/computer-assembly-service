package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/rs/zerolog"
)

type Client interface {
	ByID(context.Context, string) (*componentDomain.Component, error)
	Create(context.Context, *componentDomain.Component) (string, error)
	Delete(context.Context, string) error
	List(context.Context, componentDomain.FilterComponent) ([]*componentDomain.Component, error)
	Update(context.Context, string, *componentDomain.Component, []string) error
}

type ComponentUseCase struct {
	logger          *zerolog.Logger
	componentClient Client
}

func NewComponentUseCase(logger *zerolog.Logger, componentClient Client) *ComponentUseCase {
	return &ComponentUseCase{
		logger:          logger,
		componentClient: componentClient,
	}
}
