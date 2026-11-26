package order

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	"github.com/azoma13/computer-assembly-service/shared/response"
)

// PayOrder godoc
// @Summary Оплатить заказ по id
// @Description Оплатить заказ по id
// @Tags order
// @Accept json
// @Produce json
// @Param id path string true "Order UUID"
// @Param request body model.PayOrderRequest true "Оплата заказа"
// @Success 200 {object} model.PayOrderResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders/{id}/pay_order [post]
func (h *OrderHandler) PayOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid order id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid order id"))

			return
		}

		var req model.PayOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.logger.Error().Str("error", "bad request").Msg("invalid request body")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		payment, err := h.order.ExecutePay(r.Context(), uuid, req.UserUUID, orderDomain.PaymentMethod(req.Method))
		if err != nil {
			switch {
			case errors.Is(err, orderDomain.ErrInvalidOrder):
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest(err.Error()))
			case errors.Is(err, orderDomain.ErrOrderNotFound):
				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, response.NotFound("order not found"))
			case errors.Is(err, orderDomain.ErrOrderConflict):
				render.Status(r, http.StatusConflict)
				render.JSON(w, r, response.Error("order state conflict"))
			default:
				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, response.Error("failed to pay order"))
			}
			return
		}

		render.JSON(w, r, model.PayOrderResponse{
			Status:  response.StatusOK,
			Payment: converter.PaymentToResponse(payment),
		})
	}
}
