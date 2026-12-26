package platform

import (
	"net/http"

	"github.com/rs/cors"
)

// Разрешает запросы с куками с указанного адреса фронтенда.
func CORS(origin string, next http.Handler) http.Handler {
	return cors.New(cors.Options{
		AllowedOrigins:   []string{origin},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
	}).Handler(next)
}
