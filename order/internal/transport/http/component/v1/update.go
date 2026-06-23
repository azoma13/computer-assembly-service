package v1

import "net/http"

// Update godoc
// @Summary Обновить компонент по id
// @Description Обновить компонент по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path int64 true "Component ID"
// @Param request body UpdateRequest true "тело запроса"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [patch]
func (h *ComponentHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}
