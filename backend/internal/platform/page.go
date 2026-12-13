package platform

import (
	"errors"
	"net/http"
	"strconv"
)

// PageSize — сколько записей отдавать за раз; задаётся в main из PAGE_SIZE.
var PageSize int

// Читает из запроса число по имени, например ?before_id=ID. Нет параметра — 0.
func QueryID(r *http.Request, name string) (int64, error) {
	text := r.URL.Query().Get(name)

	// параметра нет
	if text == "" {
		return 0, nil
	}

	return strconv.ParseInt(text, 10, 64)
}

// Читает ?limit=N — сколько записей отдать. Нет параметра или больше PageSize — PageSize.
func Limit(r *http.Request) (int, error) {
	text := r.URL.Query().Get("limit")

	// параметра нет — отдаём полную порцию
	if text == "" {
		return PageSize, nil
	}

	limit, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}

	// меньше одной записи просить нельзя
	if limit < 1 {
		return 0, errors.New("limit должен быть больше 0")
	}

	// больше порции не отдаём
	if limit > PageSize {
		return PageSize, nil
	}

	return limit, nil
}
