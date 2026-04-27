package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"weather-users-api/internal/domain"
)

type CityHandler struct {
	svc domain.CityService
	log *zap.Logger
}

func NewCityHandler(svc domain.CityService, log *zap.Logger) *CityHandler {
	return &CityHandler{svc: svc, log: log}
}

// @Security BearerAuth
// AddCity godoc
// @Summary Add city
// @Description Add a city for a user
// @Tags cities
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param city body domain.AddCityInput true "City input"
// @Success 201 {object} domain.City
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{id}/cities [post]
func (h *CityHandler) Add(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	var in domain.AddCityInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, h.log, err)
		return
	}

	city, err := h.svc.Add(r.Context(), userID, in)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, city)
}

// @Security BearerAuth
// ListCities godoc
// @Summary List cities
// @Description List cities for a user
// @Tags cities
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {array} domain.City
// @Failure 500 {object} map[string]string
// @Router /users/{id}/cities [get]
func (h *CityHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	cities, err := h.svc.List(r.Context(), userID)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, cities)
}

// @Security BearerAuth
// DeleteCity godoc
// @Summary Delete city
// @Description Delete a user city
// @Tags cities
// @Param id path string true "User ID"
// @Param city_id path string true "City ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{id}/cities/{city_id} [delete]
func (h *CityHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	cityID := chi.URLParam(r, "city_id")

	if err := h.svc.Delete(r.Context(), userID, cityID); err != nil {
		writeError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
