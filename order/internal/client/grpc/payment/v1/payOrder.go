package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/convertor"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

func (c *PaymentClient) PayOrder(ctx context.Context, orderUUID, userUUID string, paymentMethod orderDomain.PaymentMethod) (orderDomain.Payment, error) {
	fn := "internal.client.grpc.payment.v1.payOrder"

	    req := &paymentV1.PayOrderRequest{
        OrderUuid:     orderUUID,
        UserUuid:      userUUID,
        PaymentMethod: convertor.MapDomainPaymentMethodToGrpc(paymentMethod), 
    }

	res, err := c.client.PayOrder(ctx, req)
    if err != nil {
        return orderDomain.Payment{}, fmt.Errorf("%s: %w", fn, err)
    }

	return orderDomain.Payment{
		TransactionUUID: res.TransactionUuid,
		PaymentMethod: &paymentMethod,
		PaymentAt: res.CreatedAt.AsTime(),
	}, nil
}