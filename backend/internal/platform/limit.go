package platform

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func LimitBody(maxUpload int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		limit := int64(1 << 20)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			limit = maxUpload
		}

		if r.ContentLength > limit {
			io.CopyN(io.Discard, r.Body, maxUpload)
			message := fmt.Sprintf("слишком большой запрос: можно не больше %d МБ", limit>>20)
			WriteJSON(w, 413, map[string]string{"error": message})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}
