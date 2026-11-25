package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *ComponentUseCase) ExecuteUpdate(
	ctx context.Context,
	uuid string,
	patch componentDomain.ComponentPatch,
) error {
	current, err := uc.componentClient.ByID(ctx, uuid)
	if err != nil {
		return err
	}

	fields := patch.Apply(current)
	return uc.componentClient.Update(ctx, uuid, current, fields)
}
