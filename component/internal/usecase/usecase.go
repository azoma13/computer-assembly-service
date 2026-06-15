package usecase

import (
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
	"github.com/rs/zerolog"
)

type DependenciesUseCase struct {
	Logger *zerolog.Logger
}

type UseCases struct {
	Component *component.ComponentUseCases
}

func NewUseCases(deps DependenciesUseCase) *UseCases {
	return &UseCases{
		Component: component.NewComponentUseCases(deps.Logger),
	}
}