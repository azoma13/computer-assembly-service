package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *ComponentUseCase) ExecuteList(ctx context.Context, filter componentDomain.FilterComponent) ([]*componentDomain.Component, error) {
	fn := "internal.usecase.component.list"
	logs := uc.logger.Error().Str("fn", fn)

	components, err := uc.componentClient.List(ctx, filter)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get list components by filter")
		return nil, err
	}

	return components, nil
}
