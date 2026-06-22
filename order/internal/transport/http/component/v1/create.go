package v1

import "net/http"

// Create godoc
// @Summary Создание нового компонента
// @Description Создание новой компонента
// @Tags component
// @Accept json
// @Produce json
// @Param request body CreateRequest true "тело запроса"
// @Success 200 {object} CreateResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/create [post]
func (h *ComponentHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	}
}