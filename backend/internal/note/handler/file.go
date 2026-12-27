package handler

import (
	"net/http"

	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *NoteHandler) Download(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	url, err := h.repo.Download(platform.CurrentProfileID(r), id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	filehandler.WriteDownload(w, url)
}
