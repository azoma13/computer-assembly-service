package v1

import (
	"github.com/azoma13/computer-assembly-service/order/internal/client/grpc"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

var _ grpc.PaymentClient = (*PaymentClient)(nil)

type PaymentClient struct {
	client paymentV1.PaymentsClient
}

func NewPaymentClient(client paymentV1.PaymentsClient) *PaymentClient {
	return &PaymentClient{
		client: client,
	}
}