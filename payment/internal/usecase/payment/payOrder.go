package payment

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type PayOrderUseCase struct {
	logger *zerolog.Logger
}

func NewPayOrderUseCase(
	logger *zerolog.Logger,
) *PayOrderUseCase {
	return &PayOrderUseCase{
		logger: logger,
	}
}

func (uc *PayOrderUseCase) Execute(ctx context.Context, orderID uuid.UUID) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// This simulated provider uses the order UUID as its idempotency key.
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("cas/payment/v1/order/"+orderID.String())).String(), nil
}
