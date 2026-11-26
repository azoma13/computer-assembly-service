package payment

import (
	"context"

	"github.com/google/uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

func (s *serverAPI) PayOrder(ctx context.Context, req *paymentV1.PayOrderRequest) (*paymentV1.PayOrderResponse, error) {
	orderID, err := uuid.Parse(req.GetOrderUuid())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order UUID")
	}
	if err := uuid.Validate(req.GetUserUuid()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user UUID")
	}
	switch req.GetPaymentMethod() {
	case paymentV1.PaymentMethod_PAYMENT_METHOD_CARD, paymentV1.PaymentMethod_PAYMENT_METHOD_CASH, paymentV1.PaymentMethod_PAYMENT_METHOD_SBP:
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
	}
	transactionUUID, err := s.paymentUC.PayOrder.Execute(ctx, orderID)
	if err != nil {
		return nil, status.FromContextError(err).Err()
	}

	return &paymentV1.PayOrderResponse{
		TransactionUuid: transactionUUID,
		PaymentAt:       timestamppb.Now(),
	}, nil
}
