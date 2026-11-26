package usecase

import (
	"github.com/rs/zerolog"

	domain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
)

type UseCase struct {
	Component *component.ComponentUseCase
}

func NewUseCase(repo domain.ComponentRepository, logger *zerolog.Logger) *UseCase {
	return &UseCase{
		Component: component.NewComponentUseCase(repo, logger),
	}
}
