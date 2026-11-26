package order

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecuteByID(ctx context.Context, uuid string) (*orderDomain.Order, error) {
	fn := "internal.usecase.order.byID"

	id, err := parseUUID(uuid, "order")
	if err != nil {
		return nil, err
	}
	logs := uc.logger.With().Str("fn", fn).Str("order_uuid", id).Logger()

	order, err := uc.orderRepo.ByID(ctx, uuid)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to get order by id")
		return &orderDomain.Order{}, err
	}
	if len(order.ComponentUUIDs) == 0 {
		return order, nil
	}

	components, err := uc.lookupComponents(ctx, order.ComponentUUIDs)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to get list components by filter")
		return nil, err
	}

	order.Components = make([]*componentDomain.Component, 0, len(order.ComponentUUIDs))
	for _, componentUUID := range order.ComponentUUIDs {
		if component, found := components[componentUUID]; found {
			order.Components = append(order.Components, component)
		}
	}

	return order, nil
}
