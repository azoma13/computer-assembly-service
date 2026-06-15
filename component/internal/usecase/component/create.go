package component

import "github.com/rs/zerolog"

type CreateUseCase struct {
	Logger *zerolog.Logger
}

func NewCreateUseCase(logger *zerolog.Logger) *CreateUseCase {
	return &CreateUseCase{
		Logger: logger,
	}
}