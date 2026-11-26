package v1

import (
	"net/http"
	"strings"

	"github.com/go-chi/render"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/response"
)

// Create godoc
// @Summary Создание нового компонента
// @Description Создание новой компонента
// @Tags component
// @Accept json
// @Produce json
// @Param request body model.CreateComponentRequest true "тело запроса"
// @Success 201 {object} model.CreateComponentResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/create [post]
func (h *ComponentHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.CreateComponentRequest
		if err := render.Decode(r, &req); err != nil {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		if req.Manufacturer != nil {
			req.Manufacturer.Name = strings.TrimSpace(req.Manufacturer.Name)
		}
		if body, invalid := response.Validate(req); invalid {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, body)
			return
		}
		category, err := converter.ParseComponentCategory(req.Category)
		if err != nil {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("invalid category"))
			return
		}

		uuid, err := h.component.ExecuteCreate(r.Context(), converter.CreateComponentRequestToDomain(&req, category))
		if err != nil {
			h.writeError(w, r, err)
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, model.CreateComponentResponse{UUID: uuid})
	}
}
