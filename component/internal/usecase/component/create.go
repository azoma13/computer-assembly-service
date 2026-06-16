package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/rs/zerolog"
)

type CreateUseCase struct {
	componentRepo componentDomain.ComponentRepository

	logger *zerolog.Logger
}

func NewCreateUseCase(
	componentRepo componentDomain.ComponentRepository,
	logger *zerolog.Logger,
) *CreateUseCase {
	return &CreateUseCase{
		componentRepo: componentRepo,
		logger: logger,
	}
}

func (uc *CreateUseCase) Execute(ctx context.Context, component componentDomain.Component) (string, error) {
	id, err := uc.componentRepo.Create(ctx, component)
	if err != nil {
		return "", err
	}
	return id, nil
}