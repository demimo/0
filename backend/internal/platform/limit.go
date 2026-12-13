package platform

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Ограничивает размер тела запроса: форма с файлом — не больше maxUpload байт,
// всё остальное (JSON) — не больше 1 МБ.
// Запрос заранее сообщает размер — если он больше, сразу отвечаем 413;
// если не сообщает — чтение тела оборвётся на лимите.
func LimitBody(maxUpload int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// лимит: для формы с файлом — свой, для остального — 1 МБ
		limit := int64(1 << 20)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			limit = maxUpload
		}

		// запрос заранее больше лимита — не разбираем его и отвечаем 413.
		// Тело сначала дочитываем впустую (не больше maxUpload): клиент, особенно
		// за прокси Docker, ждёт ответа только после того, как отправит тело целиком
		if r.ContentLength > limit {
			io.CopyN(io.Discard, r.Body, maxUpload)
			message := fmt.Sprintf("слишком большой запрос: можно не больше %d МБ", limit>>20)
			WriteJSON(w, 413, map[string]string{"error": message})
			return
		}

		// размер не сообщён — обрываем чтение на лимите
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}
