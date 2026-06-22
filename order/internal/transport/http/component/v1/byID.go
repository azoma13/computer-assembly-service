package v1

import (
	"net/http"

	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	response "github.com/azoma13/computer-assembly-service/shared/api"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

// ByID godoc
// @Summary Получение компонента по id
// @Description Получение компонента по id
// @Tags component
// @Accept json
// @Produce json
// @Param id path int64 true "Component ID"
// @Success 200 {object} ByIDResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components/{id} [get]
func (h *ComponentHandler) ByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := chi.URLParam(r, "id")
		if uuid == "" {
			h.logger.Error().Str("error", "id value not passed").Msg("invalid article id")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid article id"))

			return
		}

		res, err := h.useCase.ExecuteByID(r.Context(), uuid)
		if err != nil {
			h.logger.Err(err).Msg("ошибка при создании проекта электрообогрева")
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to create pipe project"))
			return
		}

		render.JSON(w, r, converter.DomainToResponseComponent(res))
	}
}
