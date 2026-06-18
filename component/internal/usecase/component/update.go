package component

import (
	"context"

	"github.com/rs/zerolog"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

type UpdateUseCase struct {
	componentRepo componentDomain.ComponentRepository
	logger        *zerolog.Logger
}

func NewUpdateUseCase(
	componentRepo componentDomain.ComponentRepository,
	logger *zerolog.Logger,
) *UpdateUseCase {
	return &UpdateUseCase{
		componentRepo: componentRepo,
		logger:        logger,
	}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, uuid string, component componentDomain.Component) error {
	fn := "component.internal.usecase.component.update"
	logs := uc.logger.Error().Str("fn", fn)

	if err := uc.componentRepo.Update(ctx, uuid, component); err != nil {
		logs.Str("error", err.Error()).Msg("failed to update component")
		return err
	}

	return nil
}
