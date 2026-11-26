package v1

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/response"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

// Update godoc
// @Summary Обновить компонент по id
// @Description Обновить компонент по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path string true "Component UUID"
// @Param request body model.UpdateComponentRequest true "Частичные данные компонента"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [patch]
func (h *ComponentHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid component id")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid component id"))

			return
		}

		var req model.UpdateComponentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		// An omitted or null dimensions field leaves it unchanged. A provided
		// object must contain all four positive measurements.
		if req.Manufacturer != nil {
			req.Manufacturer.Name = strings.TrimSpace(req.Manufacturer.Name)
		}
		if body, invalid := response.Validate(req); invalid {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, body)
			return
		}
		patch := componentDomain.ComponentPatch{
			Name:          req.Name,
			Description:   req.Description,
			Price:         req.Price,
			QuantityStock: req.QuantityStock,
			Tags:          req.Tags,
		}

		if req.Category != nil {
			category, err := converter.ParseComponentCategory(*req.Category)
			if err != nil {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest("invalid category"))
				return
			}
			patch.Category = &category
		}

		if req.Dimensions != nil {
			patch.Dimensions = converter.DimensionsToModel(*req.Dimensions)
		}
		if req.Manufacturer != nil {
			patch.Manufacturer = converter.ManufacturerToModel(*req.Manufacturer)
		}
		if req.Metadata != nil {
			metadata := make(map[string]componentDomain.Metadata, len(*req.Metadata))
			for key, value := range *req.Metadata {
				metadata[key] = componentDomain.Metadata(value)
			}
			patch.Metadata = &metadata
		}

		if patch == (componentDomain.ComponentPatch{}) {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("no fields to update"))
			return
		}

		if err := h.component.ExecuteUpdate(r.Context(), id.String(), patch); err != nil {
			h.writeError(w, r, err)
			return
		}

		render.JSON(w, r, response.OK())
	}
}
