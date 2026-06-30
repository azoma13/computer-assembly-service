package order

import (
	"context"
	"fmt"
	"strings"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecuteUpdate(ctx context.Context, uuid string, update orderDomain.UpdateOrder) error {
	fn := "internal.usecase.order.update"
	logs := uc.logger.Error().Str("fn", fn)

	order, err := uc.orderRepo.ByID(ctx, uuid)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get order by uuid")
		return err
	}

	if order.Status != orderDomain.OrderStatusExpectPayment {
		logs.Str("error", "failed status order prevents the update").Msg("failed to update order by uuid")
		return fmt.Errorf("%s: %s", fn, "failed status order prevents the update")
	}

	newComponents := make([]string, 0, len(order.ComponentUUIDs)-len(update.DeleteOrders)+len(update.AddOrders))
	for _, componentUUID := range order.ComponentUUIDs {
		_, ok := update.DeleteOrders[componentUUID]
		if ok {
			continue
		}

		newComponents = append(newComponents, componentUUID)
	}

	for componentUUID := range update.AddOrders {
		newComponents = append(newComponents, componentUUID)
	}

	order.ComponentUUIDs = newComponents

	filter := componentDomain.FilterComponent{
		UUIDs: order.ComponentUUIDs,
	}

	components, err := uc.componentClient.List(ctx, filter)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get list components by filter")
		return err
	}

	if len(components) != len(order.ComponentUUIDs) {
		foundMap := make(map[string]bool)
		for _, comp := range components {
			foundMap[comp.UUID] = true
		}
		var missing []string
		for _, uuid := range order.ComponentUUIDs {
			if !foundMap[uuid] {
				missing = append(missing, uuid)
			}
		}
		logs.Str("missing", strings.Join(missing, ",")).Msg("some components not found")
		return fmt.Errorf("components not found: %v", missing)
	}

	var totalPrice float64
	for _, comp := range components {
		totalPrice += comp.Price
	}
	order.TotalPrice = totalPrice

	if order.Status == "" {
		order.Status = orderDomain.OrderStatusExpectPayment
	}

	err = uc.orderRepo.Update(ctx, *order)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to update order by id")
		return err
	}

	return nil
}
