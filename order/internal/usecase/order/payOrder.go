package order

import (
	"context"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

func (uc *OrderUseCase) ExecutePay(ctx context.Context, uuid, userUUID string, method orderDomain.PaymentMethod) error {
	// fn := "internal.usecase.order.payOrder"

	return nil
}
