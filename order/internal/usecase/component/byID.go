package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *UseCaseComponent) ExecuteByID(ctx context.Context, uuid string) (*componentDomain.Component, error) {
	fn := "internal.usecase.component.byID"
	logs := uc.logger.Error().Str("fn", fn)

	component, err := uc.componentClient.ByID(ctx, uuid) 
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get component by id")
		return &componentDomain.Component{}, err
	}

	return component, nil 
}