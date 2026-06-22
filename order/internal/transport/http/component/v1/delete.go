package v1

import "net/http"

// Delete godoc
// @Summary Удаление компонента по id
// @Description Удаление компонента по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path int64 true "Component ID"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [delete]
func (h *ComponentHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}