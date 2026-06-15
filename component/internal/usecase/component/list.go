package component

import "github.com/rs/zerolog"

type ListUseCase struct {
	Logger *zerolog.Logger
}

func NewListUseCase(logger *zerolog.Logger) *ListUseCase {
	return &ListUseCase{
		Logger: logger,
	}
}