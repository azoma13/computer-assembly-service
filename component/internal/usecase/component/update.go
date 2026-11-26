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

func (uc *UpdateUseCase) Execute(ctx context.Context, uuid string, component componentDomain.Component, fields []string) error {
	if err := component.ValidateForWrite(); err != nil {
		return err
	}

	fn := "component.internal.usecase.component.update"

	if err := uc.componentRepo.Update(ctx, uuid, component, fields); err != nil {
		uc.logger.Error().Str("fn", fn).Err(err).Msg("failed to update component")
		return err
	}

	return nil
}
