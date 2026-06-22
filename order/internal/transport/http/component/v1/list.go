package v1

import "net/http"

// List godoc
// @Summary Получить список компонентов
// @Description Получить список компонентов
// @Tags component
// @Accept json
// @Produce json
// @Success 200 {object} GetResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components [get]
func (h *ComponentHandler) List() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}