package handler

import (
	"encoding/json"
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

func (h *FileHandler) GetStorage(w http.ResponseWriter, r *http.Request) {
	used, quota, err := h.fileService.Usage(platform.CurrentProfileID(r))
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]int64{"used": used, "quota": quota})
}

func (h *FileHandler) PrepareUpload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size *int64 `json:"size"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Size == nil {
		platform.WriteError(w, service.ErrInvalidUpload)
		return
	}
	ticket, err := h.fileService.PrepareUpload(platform.CurrentProfileID(r), models.Upload{
		Name: req.Name, Type: req.Type, Size: *req.Size,
	})
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	platform.WriteJSON(w, http.StatusCreated, ticket)
}

func WriteDownload(w http.ResponseWriter, url string) {
	w.Header().Set("Cache-Control", "no-store")
	platform.WriteJSON(w, http.StatusOK, map[string]string{"url": url})
}
