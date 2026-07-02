package order

import (
	"context"
	"errors"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecutePay(ctx context.Context, orderUUID, userUUID string, method orderDomain.PaymentMethod) (int64, error) {
	fn := "internal.usecase.order.payOrder"
	logs := uc.logger.Error().Str("fn", fn)

	order, err := uc.orderRepo.ByID(ctx, orderUUID)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get order by uuid")
		return 0, err
	}

	if order.Status != orderDomain.OrderStatusExpectPayment {
		logs.Msg("order status is not expect payment")
		return 0, errors.New("order status is not expect payment")
	}
	transactionUUID, err := uc.paymentClient.PayOrder(ctx, orderUUID, userUUID, method)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create component")
		return 0, err
	}

	id, err := uc.paymentRepo.Create(ctx, orderUUID, orderDomain.Payment{
		TransactionUUID: transactionUUID.TransactionUUID,
		PaymentMethod:   &method,
		PaymentAt:       transactionUUID.PaymentAt,
	})
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to create payment record")
		return 0, err
	}

	order.Status = orderDomain.OrderStatusPaid
	if err = uc.orderRepo.Update(ctx, *order); err != nil {
		logs.Str("error", err.Error()).Msg("failed to update order by uuid")
		return 0, err
	}

	return id, nil
}
