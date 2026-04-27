package handler

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	_ "weather-users-api/docs"
	"weather-users-api/internal/domain"
	appMiddleware "weather-users-api/internal/middleware"
)

func NewRouter(
	log *zap.Logger,
	tokenProvider domain.TokenProvider,
	authH *AuthHandler,
	userH *UserHandler,
	cityH *CityHandler,
	weatherH *WeatherHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(appMiddleware.Recoverer(log))
	r.Use(appMiddleware.Logger(log))
	r.Use(chiMiddleware.Compress(5))
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authH.Register)
		r.Post("/login", authH.Login)
		r.Post("/refresh", authH.Refresh)
		r.Post("/restore", authH.Restore)
	})

	r.Route("/users", func(r chi.Router) {
		r.Use(appMiddleware.AuthRequired(tokenProvider))
		r.Post("/", userH.Create)
		r.Get("/", userH.List)

		r.Route("/{id}", func(r chi.Router) {
			r.Use(appMiddleware.AuthorizePathUserOrAdmin("id"))
			r.Get("/", userH.GetByID)
			r.Put("/", userH.Update)
			r.Delete("/", userH.Delete)

			r.Route("/cities", func(r chi.Router) {
				r.Post("/", cityH.Add)
				r.Get("/", cityH.List)
				r.Delete("/{city_id}", cityH.Delete)
			})

			r.Get("/weather", weatherH.GetWeather)
			r.Get("/weather/history", weatherH.GetHistory)
		})
	})

	return r
}
