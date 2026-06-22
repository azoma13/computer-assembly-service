package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *UseCaseComponent) ExecuteUpdate(ctx context.Context, component *componentDomain.Component) (error) {
	fn := "internal.usecase.component.update"
	logs := uc.logger.Error().Str("fn", fn)

	if err := uc.componentClient.Update(ctx, component); err != nil {
		logs.Str("error", err.Error()).Msg("failed to update component by id")
		return err
	}

	return nil 
}