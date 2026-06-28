package component

import (
	"context"

	"github.com/google/uuid"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *ComponentUseCase) ExecuteCreate(ctx context.Context, component componentDomain.Component) (string, error) {
	fn := "internal.usecase.component.create"
	logs := uc.logger.Error().Str("fn", fn)

	component.UUID = uuid.New().String()
	componentUUID, err := uc.componentClient.Create(ctx, &component)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create component")
		return "", err
	}

	return componentUUID, nil
}
