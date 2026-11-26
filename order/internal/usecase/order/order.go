package order

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	payment "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/payment/v1"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
)

type OrderUseCase struct {
	logger          *zerolog.Logger
	paymentClient   *payment.PaymentClient
	componentClient *component.ComponentClient
	orderRepo       orderDomain.OrderRepository
	paymentRepo     orderDomain.PaymentRepository
}

func NewOrderUseCase(logger *zerolog.Logger, repos postgres.Repository, paymentClient *payment.PaymentClient, componentClient *component.ComponentClient) *OrderUseCase {
	return &OrderUseCase{
		logger:          logger,
		paymentClient:   paymentClient,
		componentClient: componentClient,
		orderRepo:       repos.Order,
		paymentRepo:     repos.Payment,
	}
}

func parseUUID(value, field string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return "", fmt.Errorf("%w: invalid %s UUID", orderDomain.ErrInvalidOrder, field)
	}
	return id.String(), nil
}

func componentIDs(values []string) ([]string, error) {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid component UUID %q", orderDomain.ErrInvalidOrder, raw)
		}
		key := id.String()
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			result = append(result, key)
		}
	}
	return result, nil
}

func (uc *OrderUseCase) calculateTotal(ctx context.Context, ids []string) (float64, error) {
	if len(ids) == 0 {
		return 0, fmt.Errorf("%w: an order must contain at least one component", orderDomain.ErrInvalidOrder)
	}
	components, err := uc.lookupComponents(ctx, ids)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, id := range ids {
		component, found := components[id]
		if !found {
			return 0, fmt.Errorf("%w: component %s not found", orderDomain.ErrInvalidOrder, id)
		}
		total += component.Price
	}
	return total, nil
}

func (uc *OrderUseCase) lookupComponents(ctx context.Context, ids []string) (map[string]*componentDomain.Component, error) {
	components, err := uc.componentClient.List(ctx, componentDomain.FilterComponent{UUIDs: ids})
	if err != nil {
		return nil, fmt.Errorf("get order components: %w", err)
	}
	byID := make(map[string]*componentDomain.Component, len(components))
	for _, component := range components {
		if component != nil {
			byID[component.UUID] = component
		}
	}
	return byID, nil
}
