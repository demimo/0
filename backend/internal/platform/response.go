package platform

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func NewError(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

func WriteJSON(w http.ResponseWriter, status int, v any) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(v)
}

func BadRequest(w http.ResponseWriter, msg string) {
	WriteJSON(w, 400, map[string]string{"error": msg})
}

func WriteError(w http.ResponseWriter, err error) {

	var known *Error
	if errors.As(err, &known) {
		WriteJSON(w, known.Status, map[string]string{"error": known.Message})
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		WriteJSON(w, 404, map[string]string{"error": "не найдено"})
		return
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteJSON(w, 413, map[string]string{"error": "слишком большой запрос"})
		return
	}

	log.Printf("internal error: %v", err)
	WriteJSON(w, 500, map[string]string{"error": "внутренняя ошибка"})
}

func PathID(r *http.Request, name string) (int64, error) {
	text := r.PathValue(name)
	return strconv.ParseInt(text, 10, 64)
}
