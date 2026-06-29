package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	_ "github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	response "github.com/azoma13/computer-assembly-service/shared/api"
)

// ByID godoc
// @Summary Получение компонента по id
// @Description Получение компонента по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path string true "Component ID"
// @Success 200 {object} model.ByIDComponentResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [get]
func (h *ComponentHandler) ByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid component id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid component id"))

			return
		}

		res, err := h.component.ExecuteByID(r.Context(), uuid)
		if err != nil {
			h.logger.Err(err).Msg("ошибка при получении компонента по его uuid")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get component by uuid"))

			return
		}

		render.JSON(w, r, converter.DomainComponentToResponseByID(res))
	}
}

// TODO: реализовать правильно возврат ошибок и логгирование
