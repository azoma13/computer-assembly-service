package order

import (
	"context"
	"fmt"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecutePay(ctx context.Context, orderUUID, userUUID string, method orderDomain.PaymentMethod) (orderDomain.Payment, error) {
	const fn = "internal.usecase.order.payOrder"
	id, err := parseUUID(orderUUID, "order")
	if err != nil {
		return orderDomain.Payment{}, err
	}
	userID, err := parseUUID(userUUID, "user")
	if err != nil {
		return orderDomain.Payment{}, err
	}

	switch method {
	case orderDomain.PaymentMethodCash, orderDomain.PaymentMethodCard, orderDomain.PaymentMethodSbp:
	default:
		return orderDomain.Payment{}, fmt.Errorf("%w: invalid payment method", orderDomain.ErrInvalidOrder)
	}

	logger := uc.logger.With().Str("fn", fn).Str("order_uuid", id).Logger()
	stored, err := uc.paymentRepo.PreparePayment(ctx, id, userID, method)
	if err != nil {
		logger.Error().Err(err).Msg("failed to prepare order payment")
		return orderDomain.Payment{}, err
	}
	if stored != nil {
		logger.Debug().Msg("returning stored payment")
		return *stored, nil
	}

	payment, err := uc.paymentClient.PayOrder(ctx, id, userID, method)
	if err != nil {
		logger.Warn().Err(err).Msg("payment RPC failed; reservation retained for retry")
		return orderDomain.Payment{}, fmt.Errorf("pay order: %w", err)
	}

	saved, created, err := uc.paymentRepo.CompletePayment(ctx, id, method, payment)
	if err != nil {
		logger.Error().Err(err).Msg("failed to complete order payment")
		return orderDomain.Payment{}, err
	}

	if created {
		logger.Info().Msg("order payment committed")
	} else {
		logger.Debug().Msg("returning stored payment")
	}

	return saved, nil
}
