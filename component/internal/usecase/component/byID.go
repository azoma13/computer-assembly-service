package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/rs/zerolog"
)

type ByIDUseCase struct {
	Logger *zerolog.Logger
}

func NewByIDUseCase(logger *zerolog.Logger) *ByIDUseCase {
	return &ByIDUseCase{
		Logger: logger,
	}
}

func (uc *ByIDUseCase) Execute(ctx context.Context, uuid string) (*componentDomain.Component, error) {
	return &componentDomain.Component{}, nil
}