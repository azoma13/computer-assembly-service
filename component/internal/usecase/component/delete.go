package component

import "github.com/rs/zerolog"

type DeleteUseCase struct {
	Logger *zerolog.Logger
}

func NewDeleteUseCase(logger *zerolog.Logger) *DeleteUseCase {
	return &DeleteUseCase{
		Logger: logger,
	}
}