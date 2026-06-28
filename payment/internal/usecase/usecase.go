package usecase

import (
	"github.com/azoma13/computer-assembly-service/payment/internal/usecase/payment"
	"github.com/rs/zerolog"
)

type UseCase struct {
	Payment *payment.PaymentUseCase
}

func NewUseCase(logger *zerolog.Logger) *UseCase {
	return &UseCase{
		Payment: payment.NewPaymentUseCase(logger),
	}
}
