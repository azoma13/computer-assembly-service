package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	_ "github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/api"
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

		updateFields := make(map[string]interface{})

		if req.Name != nil {
			updateFields["name"] = *req.Name
		}
		if req.Description != nil {
			updateFields["description"] = *req.Description
		}
		if req.Price != nil {
			updateFields["price"] = *req.Price
		}
		if req.QuantityStock != nil {
			updateFields["quantity_stock"] = *req.QuantityStock
		}
		if req.Category != nil {
			cat, err := converter.CategoryToProto(*req.Category)
			if err != nil {
				h.logger.Err(err).Msg("invalid category")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest("invalid category"))
				return
			}
			updateFields["category"] = cat
		}
		if req.Dimensions != nil {
			updateFields["dimensions"] = converter.DimensionsToModel(*req.Dimensions)
		}
		if req.Manufacturer != nil {
			updateFields["manufacturer"] = converter.ManufacturerToModel(*req.Manufacturer)
		}
		if req.Tags != nil {
			updateFields["tags"] = *req.Tags
		}
		if req.Metadata != nil {
			protoMeta, err := converter.MetadataToProto(*req.Metadata)
			if err != nil {
				h.logger.Err(err).Msg("invalid metadata")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest("invalid metadata"))
				return
			}
			updateFields["metadata"] = protoMeta
		}

		if len(updateFields) == 0 {
			h.logger.Error().Msg("ошибка при обновлении компонента, не указаны поля")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("no fields to update"))
			return
		}

		err := h.component.ExecuteUpdate(r.Context(), uuid, updateFields)
		if err != nil {
			if errors.Is(err, componentDomain.ErrComponentNotFound) {
				h.logger.Err(err).Str("uuid", uuid).Msg("ошибка компонент с данным uuid не найден")
				w.WriteHeader(http.StatusNotFound)
				render.JSON(w, r, response.Error("component not found"))

				return
			}
			h.logger.Err(err).Msg("ошибка при обновлении компонента по его uuid")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to update component by uuid"))

			return
		}

		render.JSON(w, r, response.OK())
	}
}
