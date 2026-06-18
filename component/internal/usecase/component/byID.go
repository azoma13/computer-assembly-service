package component

import (
	"context"

	"github.com/rs/zerolog"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

type ByIDUseCase struct {
	componentRepo componentDomain.ComponentRepository
	logger        *zerolog.Logger
}

func NewByIDUseCase(
	componentRepo componentDomain.ComponentRepository,
	logger *zerolog.Logger,
) *ByIDUseCase {
	return &ByIDUseCase{
		componentRepo: componentRepo,
		logger:        logger,
	}
}

func (uc *ByIDUseCase) Execute(ctx context.Context, uuid string) (componentDomain.Component, error) {
	fn := "component.internal.usecase.component.byID"
	logs := uc.logger.Error().Str("fn", fn)

	component, err := uc.componentRepo.ByID(ctx, uuid)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get component by id")
		return componentDomain.Component{}, err
	}

	return component, nil
}
