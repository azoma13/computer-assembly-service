package order

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	response "github.com/azoma13/computer-assembly-service/shared/response"
)

// Delete godoc
// @Summary Удаление заказа по id
// @Description Удаление заказа по id
// @Tags order
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders/{id} [delete]
func (h *OrderHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid order id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid order id"))

			return
		}

		err := h.order.ExecuteDelete(r.Context(), uuid)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to delete order by uuid"))
			return
		}

		render.JSON(w, r, response.OK())
	}
}
