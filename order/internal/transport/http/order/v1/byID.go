package order

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	_ "github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/api"
)

// ByID godoc
// @Summary Получение заказа по id
// @Description Получение заказа по id
// @Tags order
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} model.ByIDOrderResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders/{id} [get]
func (h *OrderHandler) ByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid order id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid order id"))

			return
		}

		res, err := h.order.ExecuteByID(r.Context(), uuid)
		if err != nil {
			h.logger.Err(err).Msg("ошибка при получении заказа по его uuid")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get order by uuid"))

			return
		}

		render.JSON(w, r, converter.DomainOrderToResponseByID(res))
	}
}
