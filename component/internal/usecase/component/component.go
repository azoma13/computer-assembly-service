package component

import (
	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/rs/zerolog"
)

type ComponentUseCase struct {
	Create *CreateUseCase
}

func NewComponentUseCase(componentRepo componentDomain.ComponentRepository, logger *zerolog.Logger) *ComponentUseCase {
	return &ComponentUseCase{
		Create: NewCreateUseCase(componentRepo, logger),
	}
}