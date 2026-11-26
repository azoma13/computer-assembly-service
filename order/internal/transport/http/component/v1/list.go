package v1

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/render"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/converter"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	"github.com/azoma13/computer-assembly-service/shared/money"
	response "github.com/azoma13/computer-assembly-service/shared/response"
)

// List godoc
// @Summary Получить список компонентов
// @Description Получить список компонентов
// @Tags component
// @Accept json
// @Produce json
// @Param  		 page 		   query  int 		false  "Номер страницы"
// @Param      	 per_page 	   query  int 	 	false  "Количество объектов на странице"
// @Param 		 search 	   query  string    false  "Поиск"
// @Param        uuids         query  []string  false  "Список UUID через запятую"
// @Param        names         query  []string  false  "Названия через запятую"
// @Param        min_price     query  number    false  "Минимальная цена"
// @Param        max_price     query  number    false  "Максимальная цена"
// @Param        min_qty_stock query  int       false  "Минимальное количество на складе"
// @Param        categories    query  []string  false  "Категории через запятую"
// @Param        countries     query  []string  false  "Страны производителя через запятую"
// @Param        tags          query  []string  false  "Теги через запятую"
// @Success 200 {array}  model.ByIDComponentResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/components [get]
func (h *ComponentHandler) List() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var filter componentDomain.FilterComponent
		var err error
		filter.Page = 1
		if pageStr := r.URL.Query().Get("page"); pageStr != "" {
			filter.Page, err = strconv.ParseInt(pageStr, 0, 64)
			if err != nil {
				h.logger.Error().Str("error", "page value not valid").Msg("invalid page value")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid page value"))

				return
			}
		}

		filter.PerPage = 10
		if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
			filter.PerPage, err = strconv.ParseInt(perPageStr, 0, 64)
			if err != nil {
				h.logger.Error().Str("error", "per page value not valid").Msg("invalid per page value")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid per page value"))

				return
			}
		}

		filter.Search = r.URL.Query().Get("search")
		if filter.Search == "" {
			filter.Search = r.URL.Query().Get("query")
		}

		if uuids := r.URL.Query().Get("uuids"); uuids != "" {
			filter.UUIDs = strings.Split(uuids, ",")
		}

		if names := r.URL.Query().Get("names"); names != "" {
			filter.Names = strings.Split(names, ",")
		}

		if minPrice := r.URL.Query().Get("min_price"); minPrice != "" {
			filter.MinPrice, err = money.Parse(minPrice)
			if err != nil || filter.MinPrice > componentDomain.MaxPrice {
				h.logger.Error().Str("error", "min price value not valid").Msg("invalid component min price")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid component min price"))

				return
			}
		}

		if maxPrice := r.URL.Query().Get("max_price"); maxPrice != "" {
			filter.MaxPrice, err = money.Parse(maxPrice)
			if err != nil || filter.MaxPrice > componentDomain.MaxPrice {
				h.logger.Error().Str("error", "max price value not valid").Msg("invalid component max price")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid component max price"))

				return
			}
		}

		if minQuantityStock := r.URL.Query().Get("min_qty_stock"); minQuantityStock != "" {
			var err error
			filter.MinQuantityStock, err = strconv.ParseInt(minQuantityStock, 0, 64)
			if err != nil {
				h.logger.Error().Str("error", "min quantity stock value not valid").Msg("invalid component min quantity stock")
				w.WriteHeader(http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid component min quantity stock"))

				return
			}
		}

		if category := r.URL.Query().Get("categories"); category != "" {
			for _, raw := range strings.Split(category, ",") {
				parsed, err := converter.ParseComponentCategory(strings.TrimSpace(raw))
				if err != nil {
					render.Status(r, http.StatusBadRequest)
					render.JSON(w, r, response.BadRequest("invalid category"))
					return
				}
				filter.Categories = append(filter.Categories, parsed)
			}
		}

		if country := r.URL.Query().Get("countries"); country != "" {
			filter.ManufacturerCountries = strings.Split(country, ",")
		}

		if tags := r.URL.Query().Get("tags"); tags != "" {
			filter.Tags = strings.Split(tags, ",")
		}

		if filter.MaxPrice != 0 && filter.MinPrice > filter.MaxPrice {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.BadRequest("minimum price exceeds maximum price"))
			return
		}
		res, err := h.component.ExecuteList(r.Context(), filter)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get component list"))

			return
		}

		components := make([]model.ByIDComponentResponse, 0, len(res))
		for i := range res {
			components = append(components, converter.DomainComponentToResponseByID(res[i]))
		}

		render.JSON(w, r, components)
	}
}
