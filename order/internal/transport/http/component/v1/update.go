package v1

import (
	"net/http"

	_ "github.com/azoma13/computer-assembly-service/order/internal/transport/model"
)

// Update godoc
// @Summary Обновить компонент по id
// @Description Обновить компонент по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path string true "Component ID"
// @Param request body model.Component true "тело запроса"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [patch]
func (h *ComponentHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}
