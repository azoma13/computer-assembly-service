package v1

import (
	"errors"
	"net/http"

	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/api"
)

// Create godoc
// @Summary Создание нового компонента
// @Description Создание новой компонента
// @Tags component
// @Accept json
// @Produce json
// @Param request body CreateRequest true "тело запроса"
// @Success 200 {object} CreateResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/create [post]
func (h *ComponentHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.Component
		if err := render.Decode(r, &req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		if err := response.ValidateRequest(req); err != nil {
			var validateErr validator.ValidationErrors
			if errors.As(err, &validateErr) {
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.ValidationError(validateErr))
				return
			}
		}

		res, err := h.useCase.ExecuteCreate(r.Context(), converter.RequestToDomain(&req))
		if err != nil {
			h.logger.Err(err).Msg("ошибка при добавлении нового компонента")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to create new component"))
			return
		}

		render.JSON(w, r, res)
	}
}
