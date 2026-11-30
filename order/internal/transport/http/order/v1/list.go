package order

import (
	"errors"
	"net/http"
	"strconv"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	"github.com/azoma13/computer-assembly-service/shared/response"
	"github.com/go-chi/render"
)

// List godoc
// @Summary Поиск заказов покупателя по названию
// @Tags order
// @Produce json
// @Param user_uuid query string true "UUID покупателя"
// @Param name query string true "Часть названия заказа"
// @Param page query int false "Номер страницы" default(1)
// @Success 200 {object} model.OrderSearchResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/orders [get]
func (h *OrderHandler) List() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		page := int64(1)
		if value := query.Get("page"); value != "" {
			var err error
			page, err = strconv.ParseInt(value, 10, 32)
			if err != nil {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest("invalid page"))
				return
			}
		}

		orders, hasMore, err := h.order.ExecuteList(r.Context(), query.Get("user_uuid"), query.Get("name"), page)
		if err != nil {
			if errors.Is(err, orderDomain.ErrInvalidOrder) {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.BadRequest(err.Error()))
				return
			}
			h.logger.Error().Err(err).Msg("failed to search orders by name")
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to search orders by name"))
			return
		}

		items := make([]model.OrderSearchItem, 0, len(orders))
		for _, order := range orders {
			items = append(items, model.OrderSearchItem{
				UUID:       order.UUID,
				Name:       order.Name,
				TotalPrice: order.TotalPrice,
				Status:     model.OrderStatus(order.Status),
				CreatedAt:  order.CreatedAt,
			})
		}
		render.JSON(w, r, model.OrderSearchResponse{Orders: items, HasMore: hasMore})
	}
}
