package platform

import (
	"errors"
	"net/http"
	"strconv"
)

var PageSize int

func QueryID(r *http.Request, name string) (int64, error) {
	text := r.URL.Query().Get(name)

	if text == "" {
		return 0, nil
	}

	return strconv.ParseInt(text, 10, 64)
}

func Limit(r *http.Request) (int, error) {
	text := r.URL.Query().Get("limit")

	if text == "" {
		return PageSize, nil
	}

	limit, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}

	if limit < 1 {
		return 0, errors.New("limit должен быть больше 0")
	}

	if limit > PageSize {
		return PageSize, nil
	}

	return limit, nil
}
