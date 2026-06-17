package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/rs/zerolog"
)

type DeleteUseCase struct {
	componentRepo componentDomain.ComponentRepository
	logger *zerolog.Logger
}

func NewDeleteUseCase(
	componentRepo componentDomain.ComponentRepository,
	logger *zerolog.Logger,
	) *DeleteUseCase {
	return &DeleteUseCase{
		componentRepo: componentRepo,
		logger: logger,
	}
}

func (uc *DeleteUseCase) Execute(ctx context.Context, uuid string) error {
	fn := "component.internal.usecase.component.delete"
	logs := uc.logger.Error().Str("fn", fn)

	if err := uc.componentRepo.Delete(ctx, uuid); err != nil {
		logs.Str("error", err.Error()).Msg("failed to delete component")
		return err
	}

	return nil
}
