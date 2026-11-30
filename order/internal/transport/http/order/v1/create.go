package order

import (
	"errors"
	"net/http"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/go-chi/render"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	"github.com/azoma13/computer-assembly-service/shared/response"
)

// Create godoc
// @Summary Создание нового заказа
// @Description Создание новой заказа
// @Tags order
// @Accept json
// @Produce json
// @Param request body model.CreateOrderRequest true "тело запроса"
// @Success 201 {object} model.CreateOrderResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders/create [post]
func (h *OrderHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.CreateOrderRequest
		if err := render.Decode(r, &req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("bad request"))
			return
		}

		if body, invalid := response.Validate(req); invalid {
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, body)
			return
		}

		uuid, err := h.order.ExecuteCreate(r.Context(), converter.CreateOrderRequestToDomain(&req))
		if err != nil {
			if errors.Is(err, orderDomain.ErrInvalidOrder) {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest(err.Error()))
				return
			}
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to create new order"))
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, model.CreateOrderResponse{UUID: uuid})
	}
}
