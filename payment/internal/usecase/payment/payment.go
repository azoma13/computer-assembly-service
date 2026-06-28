package payment

import "github.com/rs/zerolog"

type PaymentUseCase struct {
	PayOrder *PayOrderUseCase
}

func NewPaymentUseCase(logger *zerolog.Logger) *PaymentUseCase {
	return &PaymentUseCase{
		PayOrder: NewPayOrderUseCase(logger),
	}
}
