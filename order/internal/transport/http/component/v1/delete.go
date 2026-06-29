package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	response "github.com/azoma13/computer-assembly-service/shared/api"
)

// Delete godoc
// @Summary Удаление компонента по id
// @Description Удаление компонента по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path string true "Component ID"
// @Success 200
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [delete]
func (h *ComponentHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid component id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid component id"))

			return
		}

		err := h.component.ExecuteDelete(r.Context(), uuid)
		if err != nil {
			h.logger.Err(err).Msg("ошибка при удалении компонента по uuid")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to delete component by uuid"))
			return
		}

		render.JSON(w, r, response.OK())
	}
}
