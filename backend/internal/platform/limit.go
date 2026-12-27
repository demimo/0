package platform

import "net/http"

func LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const limit = 1 << 20
		if r.ContentLength > limit {
			WriteJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "слишком большой запрос: можно не больше 1 МБ"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}
