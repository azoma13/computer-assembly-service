package order

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/api"
)

// Update godoc
// @Summary Обновить компонент по id
// @Description Обновить компонент по id
// @Tags order
// @Accept json
// @Produce json
// @Param id path string true "Order UUID"
// @Param request body model.UpdateOrderRequest true "Частичные данные заказа"
// @Success 200
// @Failure 400 {object} response.Response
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
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		var update orderDomain.UpdateOrder
		for _, uuid := range req.DeleteComponentUUIDs {
			update.DeleteOrders[uuid] = true
		}
		for _, uuid := range req.AddComponentUUIDs {
			update.AddOrders[uuid] = true
		}

		err := h.order.ExecuteUpdate(r.Context(), uuid, update)
		if err != nil {
			if errors.Is(err, orderDomain.ErrOrderNotFound) {
				h.logger.Err(err).Str("uuid", uuid).Msg("ошибка заказ с данным uuid не найден")
				w.WriteHeader(http.StatusNotFound)
				render.JSON(w, r, response.Error("order not found"))

				return
			}
			h.logger.Err(err).Msg("ошибка при обновлении заказа по его uuid")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to update order by uuid"))

			return
		}

		render.JSON(w, r, response.OK())
	}
}
