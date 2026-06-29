package order

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecuteCreate(ctx context.Context, order orderDomain.Order) (string, error) {
	fn := "internal.usecase.order.create"
	logs := uc.logger.Error().Str("fn", fn)

	order.UUID = uuid.New().String()

	filter := componentDomain.FilterComponent{
		UUIDs: order.ComponentUUIDs,
	}

	components, err := uc.componentClient.List(ctx, filter)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get list components by filter")
		return "", err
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
		return "", fmt.Errorf("components not found: %v", missing)
	}

	var totalPrice float64
	for _, comp := range components {
		totalPrice += comp.Price
	}
	order.TotalPrice = totalPrice

	if order.Status == "" {
		order.Status = orderDomain.OrderStatusExpectPayment
	}

	uuid, err := uc.orderRepo.Create(ctx, order)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create order")
		return "", err
	}

	return uuid, nil
}
