package payment

import (
	"context"

	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *serverAPI) PayOrder(ctx context.Context, req *paymentV1.PayOrderRequest) (*paymentV1.PayOrderResponse, error) {
	transactionUUID, err := s.paymentUC.PayOrder.Execute(ctx, req.OrderUuid)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error component server")
	}

	return &paymentV1.PayOrderResponse{
		TransactionUuid: transactionUUID,
	}, nil
}
