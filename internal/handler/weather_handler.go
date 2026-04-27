package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"weather-users-api/internal/domain"
	"weather-users-api/pkg/apperrors"
)

type WeatherHandler struct {
	svc domain.WeatherService
	log *zap.Logger
}

func NewWeatherHandler(svc domain.WeatherService, log *zap.Logger) *WeatherHandler {
	return &WeatherHandler{svc: svc, log: log}
}

// @Security BearerAuth
// GetWeather godoc
// @Summary Get current weather for a user
// @Description Returns current weather for the specified user
// @Tags weather
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} interface{}
// @Failure 400 {object} apperrors.ValidationError
// @Failure 500 {object} interface{}
// @Router /users/{id}/weather [get]
func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	resp, err := h.svc.GetWeatherForUser(r.Context(), userID)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// @Security BearerAuth
// GetHistory godoc
// @Summary Get weather history for a user and city
// @Description Returns paginated weather history for the specified user and city
// @Tags weather
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param city query string true "City name"
// @Param limit query int false "Limit number of entries"
// @Success 200 {array} interface{}
// @Failure 400 {object} apperrors.ValidationError
// @Failure 500 {object} interface{}
// @Router /users/{id}/history [get]
func (h *WeatherHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")

	city := r.URL.Query().Get("city")
	if city == "" {
		writeError(w, h.log, &apperrors.ValidationError{
			Field:   "city",
			Message: "required query parameter",
		})
		return
	}

	filter := domain.HistoryFilter{City: city}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			writeError(w, h.log, &apperrors.ValidationError{
				Field:   "limit",
				Message: "must be a positive integer",
			})
			return
		}
		filter.Limit = limit
	}

	history, err := h.svc.GetHistory(r.Context(), userID, filter)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, history)
}
