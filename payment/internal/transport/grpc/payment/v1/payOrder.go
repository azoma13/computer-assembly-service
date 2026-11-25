package payment

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

func (s *serverAPI) PayOrder(ctx context.Context, req *paymentV1.PayOrderRequest) (*paymentV1.PayOrderResponse, error) {
	transactionUUID, err := s.paymentUC.PayOrder.Execute(ctx, req.OrderUuid)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error component server")
	}

	return &paymentV1.PayOrderResponse{
		TransactionUuid: transactionUUID,
		CreatedAt:       timestamppb.Now(),
	}, nil
}
