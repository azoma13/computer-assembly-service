package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	clientConverter "github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	_ "github.com/azoma13/computer-assembly-service/order/internal/transport/model"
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
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid component id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid component id"))

			return
		}

		var req model.UpdateComponentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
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
			category, err := clientConverter.ParseComponentCategory(*req.Category)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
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
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("no fields to update"))
			return
		}

		err := h.component.ExecuteUpdate(r.Context(), uuid, patch)
		if err != nil {
			if errors.Is(err, componentDomain.ErrComponentNotFound) {
				w.WriteHeader(http.StatusNotFound)
				render.JSON(w, r, response.Error("component not found"))

				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to update component by uuid"))

			return
		}

		render.JSON(w, r, response.OK())
	}
}
