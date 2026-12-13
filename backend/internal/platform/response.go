package platform

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

// Error — ошибка, которую можно показать пользователю, с HTTP-кодом ответа.
// Модули объявляют свои ошибки через NewError, а WriteError берёт код из ошибки.
type Error struct {
	Status  int    // HTTP-код ответа, например 403
	Message string // текст для пользователя
}

func (e *Error) Error() string {
	return e.Message
}

// Создаёт ошибку с HTTP-кодом status и текстом message.
func NewError(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

// Отвечает статусом status и телом v в JSON.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	// пишем заголовок и статус
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// пишем тело в JSON
	json.NewEncoder(w).Encode(v)
}

// Отвечает 400 с сообщением.
func BadRequest(w http.ResponseWriter, msg string) {
	WriteJSON(w, 400, map[string]string{"error": msg})
}

// Отвечает ошибкой с подходящим статусом.
func WriteError(w http.ResponseWriter, err error) {
	// ошибка модуля — код и текст берём из неё
	var known *Error
	if errors.As(err, &known) {
		WriteJSON(w, known.Status, map[string]string{"error": known.Message})
		return
	}

	// запись не найдена
	if errors.Is(err, sql.ErrNoRows) {
		WriteJSON(w, 404, map[string]string{"error": "не найдено"})
		return
	}

	// тело запроса больше допустимого
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteJSON(w, 413, map[string]string{"error": "слишком большой запрос"})
		return
	}

	// непредвиденная ошибка — пишем в лог, клиенту подробности не отдаём
	log.Printf("internal error: %v", err)
	WriteJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
}

// Читает из пути число по имени, например {id} или {messageId}.
func PathID(r *http.Request, name string) (int64, error) {
	text := r.PathValue(name)
	return strconv.ParseInt(text, 10, 64)
}
