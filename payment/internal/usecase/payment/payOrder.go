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

func (uc *PayOrderUseCase) Execute(ctx context.Context, orderUUID string) (string, error) {
	return uuid.New().String(), nil
}
