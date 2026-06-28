package v1

import (
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	"github.com/rs/zerolog"
)

type ComponentHandler struct {
	logger    *zerolog.Logger
	component *component.ComponentUseCase
}

func NewComponentHandler(logger *zerolog.Logger, useCase *usecase.UseCase) *ComponentHandler {
	return &ComponentHandler{
		logger:    logger,
		component: useCase.Component,
	}
}
