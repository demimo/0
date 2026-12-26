package service

import (
	"fmt"
	"net/http"

	"backend/internal/platform"
)

var ErrInvalidUpload = platform.NewError(http.StatusBadRequest, "неверные данные файла")

func quotaExceeded(used, quota int64) error {
	return platform.NewError(http.StatusRequestEntityTooLarge, fmt.Sprintf(
		"недостаточно места: занято %d МБ из %d МБ", used>>20, quota>>20,
	))
}
