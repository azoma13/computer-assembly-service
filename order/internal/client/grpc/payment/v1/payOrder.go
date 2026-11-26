package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
	"github.com/google/uuid"
)

func (c *PaymentClient) PayOrder(ctx context.Context, orderUUID, userUUID string, paymentMethod orderDomain.PaymentMethod) (orderDomain.Payment, error) {
	fn := "internal.client.grpc.payment.v1.payOrder"

	req := &paymentV1.PayOrderRequest{
		OrderUuid:     orderUUID,
		UserUuid:      userUUID,
		PaymentMethod: converter.MapDomainPaymentMethodToGrpc(paymentMethod),
	}

	res, err := c.client.PayOrder(ctx, req)
	if err != nil {
		return orderDomain.Payment{}, fmt.Errorf("%s: %w", fn, err)
	}

	if err := uuid.Validate(res.GetTransactionUuid()); err != nil {
		return orderDomain.Payment{}, fmt.Errorf("%s: invalid transaction UUID: %w", fn, err)
	}
	paymentAt := res.GetPaymentAt()
	if err := paymentAt.CheckValid(); err != nil {
		return orderDomain.Payment{}, fmt.Errorf("%s: invalid payment timestamp: %w", fn, err)
	}

	return orderDomain.Payment{
		TransactionUUID: res.TransactionUuid,
		PaymentMethod:   &paymentMethod,
		PaymentAt:       paymentAt.AsTime(),
	}, nil
}
