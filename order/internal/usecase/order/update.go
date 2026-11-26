package order

import (
	"context"
	"fmt"
	"slices"
	"strings"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecuteUpdate(ctx context.Context, uuid string, update orderDomain.UpdateOrder) error {
	fn := "internal.usecase.order.update"
	id, err := parseUUID(uuid, "order")
	if err != nil {
		return err
	}

	logs := uc.logger.With().Str("fn", fn).Str("order_uuid", id).Logger()

	additions, err := componentIDs(update.AddComponentUUIDs)
	if err != nil {
		logs.Error().Str("missing", strings.Join(additions, ",")).Msg("some additions components failed to parse")

		return err
	}

	deletions, err := componentIDs(update.DeleteComponentUUIDs)
	if err != nil {
		logs.Error().Str("missing", strings.Join(deletions, ",")).Msg("some deletions components failed to parse")
		return err
	}
	if len(additions) == 0 && len(deletions) == 0 {
		logs.Error().Msg("no component changes specified")
		return fmt.Errorf("%w: no component changes specified", orderDomain.ErrInvalidOrder)
	}

	remove := make(map[string]struct{}, len(deletions))
	for _, id := range deletions {
		remove[id] = struct{}{}
	}
	for _, id := range additions {
		if _, ok := remove[id]; ok {
			return fmt.Errorf("%w: component %s is both added and removed", orderDomain.ErrInvalidOrder, id)
		}
	}

	order, err := uc.orderRepo.ByID(ctx, id)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to load order for update")
		return err
	}

	if order.Status != orderDomain.OrderStatusExpectPayment || order.PaymentPending {
		return orderDomain.ErrOrderConflict
	}
	ids := make([]string, 0, len(order.ComponentUUIDs)+len(additions))
	present := make(map[string]struct{}, cap(ids))
	for _, id := range order.ComponentUUIDs {
		if _, deleted := remove[id]; !deleted {
			ids = append(ids, id)
			present[id] = struct{}{}
		}
	}
	for _, id := range additions {
		if _, ok := present[id]; !ok {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		logs.Warn().Msg("an order must contain at least one component")
		return fmt.Errorf("%w: an order must contain at least one component", orderDomain.ErrInvalidOrder)
	}
	if slices.Equal(order.ComponentUUIDs, ids) {
		return nil
	}

	total, err := uc.calculateTotal(ctx, ids)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to calculate order total")
		return err
	}

	order.ComponentUUIDs = ids
	order.TotalPrice = total

	if err := uc.orderRepo.UpdateComponents(ctx, *order); err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to update order by id")
		return err
	}

	return nil
}
