package platform

import (
	"log"
	"net/http"
	"time"
)

// statusWriter запоминает код ответа, чтобы записать его в лог.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Пишет в лог каждый запрос: метод, путь, код ответа и сколько он занял.
// Например: GET /me/chats 200 12ms
func LogRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// код по умолчанию — 200: его не пишут явно
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
	})
}
