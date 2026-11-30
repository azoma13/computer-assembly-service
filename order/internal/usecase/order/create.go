package order

import (
	"context"
	"strings"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/google/uuid"
)

func (uc *OrderUseCase) ExecuteCreate(ctx context.Context, order orderDomain.Order) (string, error) {
	const fn = "internal.usecase.order.create"
	logs := uc.logger.With().Str("fn", fn).Str("order_uuid", order.UUID).Logger()
	name, err := orderDomain.NormalizeName(order.Name)
	if err != nil {
		return "", err
	}
	userID, err := parseUUID(order.UserUUID, "user")
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to get list components by filter")
		return "", err
	}

	ids, err := componentIDs(order.ComponentUUIDs)
	if err != nil {
		logs.Error().Str("missing", strings.Join(ids, ",")).Msg("some components not found")
		return "", err
	}

	order.UUID = uuid.NewString()
	total, err := uc.calculateTotal(ctx, ids)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to calculate order total")
		return "", err
	}

	order.Name = name
	order.UserUUID = userID
	order.ComponentUUIDs = ids
	order.TotalPrice = total
	order.Status = orderDomain.OrderStatusExpectPayment

	id, err := uc.orderRepo.Create(ctx, order)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to create order")
		return "", err
	}

	return id, nil
}
