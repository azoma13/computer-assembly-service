package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *UseCaseComponent) ExecuteCreate(ctx context.Context, component componentDomain.Component) (string, error) {
	fn := "internal.usecase.component.create"
	logs := uc.logger.Error().Str("fn", fn)

	componentUUID, err := uc.componentClient.Create(ctx, &component) 
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create component")
		return "", err
	}

	return componentUUID, nil 
}