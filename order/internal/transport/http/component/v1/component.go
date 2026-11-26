package v1

import (
	"context"
	"errors"
	"net/http"

	domainComponent "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase/component"
	response "github.com/azoma13/computer-assembly-service/shared/response"
	"github.com/go-chi/render"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

// TODO: Use this mapping for all catalog routes, translate missing Mongo records, and align Swagger statuses.
func (h *ComponentHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	code := http.StatusInternalServerError
	body := response.Error("internal server error")
	switch {
	case errors.Is(err, domainComponent.ErrComponentNotFound), status.Code(err) == codes.NotFound:
		code, body = http.StatusNotFound, response.NotFound("component not found")
	case status.Code(err) == codes.InvalidArgument:
		code, body = http.StatusBadRequest, response.BadRequest("invalid component request")
	case status.Code(err) == codes.Unavailable:
		code, body = http.StatusServiceUnavailable, response.Error("component service unavailable")
	case errors.Is(err, context.DeadlineExceeded), status.Code(err) == codes.DeadlineExceeded:
		code, body = http.StatusGatewayTimeout, response.Error("component service timed out")
	}
	h.logger.Err(err).Int("status", code).Msg("component request failed")
	render.Status(r, code)
	render.JSON(w, r, body)
}
