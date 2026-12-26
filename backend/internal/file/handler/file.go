package handler

import (
	"errors"
	"net/http"

	"backend/internal/file/models"
	"backend/internal/file/service"
	"backend/internal/platform"
)

type FileHandler struct {
	fileService *service.FileService
}

func NewFileHandler(fileService *service.FileService) *FileHandler {
	return &FileHandler{fileService: fileService}
}

// GET /me/storage возвращает объём файлов профиля и квоту в байтах.
func (h *FileHandler) GetStorage(w http.ResponseWriter, r *http.Request) {
	used, quota, err := h.fileService.Usage(platform.CurrentProfileID(r))
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]int64{"used": used, "quota": quota})
}

// ReadUpload разбирает форму сообщения или аватара. Если поля file нет,
// возвращает nil. После обращения к сервису обработчик вызывает Upload.Close.
func ReadUpload(r *http.Request) (*models.Upload, error) {
	// Большие файлы Go сохраняет во временную папку.
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, err
		}
		return nil, platform.NewError(http.StatusBadRequest, "неверная форма")
	}
	part, header, err := r.FormFile("file")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &models.Upload{
		Reader: part,
		Name:   header.Filename,
		Type:   contentType,
		Size:   header.Size,
	}, nil
}
