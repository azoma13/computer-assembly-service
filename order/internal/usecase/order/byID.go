package order

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecuteByID(ctx context.Context, uuid string) (*orderDomain.Order, error) {
	fn := "internal.usecase.order.byID"
	logs := uc.logger.Error().Str("fn", fn)

	order, err := uc.orderRepo.ByID(ctx, uuid)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get order by id")
		return &orderDomain.Order{}, err
	}

	filter := componentDomain.FilterComponent{
		UUIDs: order.ComponentUUIDs,
	}

	components, err := uc.componentClient.List(ctx, filter)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get list components by filter")
		return nil, err
	}
	order.Components = components

	return order, nil
}
