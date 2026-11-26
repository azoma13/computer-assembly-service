package order

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	"github.com/azoma13/computer-assembly-service/shared/response"
)

// Update godoc
// @Summary Обновить заказ по id
// @Description Обновить заказ по id
// @Tags order
// @Accept json
// @Produce json
// @Param id path string true "Order UUID"
// @Param request body model.UpdateOrderRequest true "Частичные данные заказа"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders/{id} [patch]
func (h *OrderHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid order id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid order id"))

			return
		}

		var req model.UpdateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.logger.Error().Str("error", "bad request").Msg("invalid request body")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		err := h.order.ExecuteUpdate(r.Context(), uuid, orderDomain.UpdateOrder{
			AddComponentUUIDs:    req.AddComponentUUIDs,
			DeleteComponentUUIDs: req.DeleteComponentUUIDs,
		})
		if err != nil {
			if errors.Is(err, orderDomain.ErrOrderNotFound) {
				w.WriteHeader(http.StatusNotFound)
				render.JSON(w, r, response.Error("order not found"))

				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to update order by uuid"))

			return
		}

		render.JSON(w, r, response.OK())
	}
}
