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
	fn := "component.internal.usecase.component.create"
	logs := uc.logger.Error().Str("fn", fn)

	id, err := uc.componentRepo.Create(ctx, component)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create component")
		return "", err
	}
	
	return id, nil
}