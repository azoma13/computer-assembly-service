package component

import (
	"context"

	"github.com/rs/zerolog"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

type ListUseCase struct {
	componentRepo componentDomain.ComponentRepository
	logger        *zerolog.Logger
}

func NewListUseCase(
	componentRepo componentDomain.ComponentRepository,
	logger *zerolog.Logger,
) *ListUseCase {
	return &ListUseCase{
		componentRepo: componentRepo,
		logger:        logger,
	}
}

func (uc *ListUseCase) Execute(ctx context.Context, filter componentDomain.FilterComponents) ([]componentDomain.Component, error) {
	fn := "component.internal.usecase.component.list"
	logs := uc.logger.Error().Str("fn", fn)

	components, err := uc.componentRepo.List(ctx, filter)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get component list")
		return nil, err
	}

	return components, nil
}
