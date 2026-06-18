package usecase

import (
	"github.com/rs/zerolog"

	"github.com/azoma13/computer-assembly-service/component/internal/infrastructure/mongodb"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
)

type UseCase struct {
	Component *component.ComponentUseCase
}

func NewUseCase(repo *mongodb.Repository, logger *zerolog.Logger) *UseCase {
	return &UseCase{
		Component: component.NewComponentUseCase(repo.Component, logger),
	}
}
