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

func Respond(w http.ResponseWriter, status int, data any, err error) {
	if err != nil {
		WriteError(w, err)
	} else if status == http.StatusNoContent {
		w.WriteHeader(status)
	} else {
		WriteJSON(w, status, data)
	}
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

func ReadJSON(w http.ResponseWriter, r *http.Request, body any) bool {
	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		BadRequest(w, "неверный JSON")
		return false
	}
	return true
}

// Для маршрутов за RequireAuth с идентификатором ресурса {id}.
func WithID(run func(http.ResponseWriter, *http.Request, int64, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := PathID(r, "id")
		if err != nil {
			BadRequest(w, "неверный id")
			return
		}
		run(w, r, CurrentProfileID(r), id)
	}
}

func GetByID[T any](get func(int64, int64) (T, error)) http.HandlerFunc {
	return WithID(func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		result, err := get(profileID, id)
		Respond(w, http.StatusOK, result, err)
	})
}

func ActionByID(run func(int64, int64) error) http.HandlerFunc {
	return WithID(func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		Respond(w, http.StatusNoContent, nil, run(profileID, id))
	})
}
