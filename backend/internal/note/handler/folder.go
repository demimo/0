package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/note/models"
	"backend/internal/note/repository"
	"backend/internal/platform"
)

func (h *NoteHandler) Folders(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.Folders(platform.CurrentProfileID(r))
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h *NoteHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !validName(strings.TrimSpace(req.Name)) {
		platform.BadRequest(w, "название должно содержать от 1 до 120 символов в одну строку")
		return
	}
	if req.ParentID != nil && *req.ParentID < 1 {
		platform.BadRequest(w, "неверный parent_id")
		return
	}
	folder, err := h.repo.CreateFolder(platform.CurrentProfileID(r), req.ParentID, strings.TrimSpace(req.Name))
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, folder)
}

func (h *NoteHandler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !validName(strings.TrimSpace(req.Name)) {
		platform.BadRequest(w, "название должно содержать от 1 до 120 символов в одну строку")
		return
	}
	if err := h.repo.RenameFolder(platform.CurrentProfileID(r), id, strings.TrimSpace(req.Name)); err != nil {
		platform.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validIDs(ids []int64) bool {
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id < 1 || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func (h *NoteHandler) Apply(op repository.Operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			models.Selection
			FolderID *int64 `json:"folder_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			len(req.NoteIDs)+len(req.FolderIDs) == 0 || !validIDs(req.NoteIDs) || !validIDs(req.FolderIDs) ||
			(req.FolderID != nil && (*req.FolderID < 1 || op == repository.Delete)) {
			platform.BadRequest(w, "неверный список заметок или папок")
			return
		}
		if err := h.repo.Apply(platform.CurrentProfileID(r), op, req.Selection, req.FolderID); err != nil {
			platform.WriteError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
