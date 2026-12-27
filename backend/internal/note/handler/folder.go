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
			models.Destination
			Groups []models.Destination `json:"groups"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			platform.BadRequest(w, "неверный запрос")
			return
		}
		groups := req.Groups
		if len(groups) == 0 {
			groups = []models.Destination{req.Destination}
		} else if op != repository.Move || len(req.NoteIDs)+len(req.FolderIDs) > 0 || req.FolderID != nil {
			platform.BadRequest(w, "неверные группы переноса")
			return
		}
		var notes, folders []int64
		for _, g := range groups {
			if len(g.NoteIDs)+len(g.FolderIDs) == 0 || (g.FolderID != nil && (*g.FolderID < 1 || (op != repository.Move && op != repository.Copy))) {
				platform.BadRequest(w, "неверный список файлов или папок")
				return
			}
			notes = append(notes, g.NoteIDs...)
			folders = append(folders, g.FolderIDs...)
		}
		if !validIDs(notes) || !validIDs(folders) {
			platform.BadRequest(w, "неверные идентификаторы файлов или папок")
			return
		}
		result, err := h.repo.Apply(platform.CurrentProfileID(r), op, groups)
		if err != nil {
			platform.WriteError(w, err)
			return
		}
		if op == repository.Restore || (op == repository.Copy && r.URL.Query().Get("return_ids") == "1") {
			platform.WriteJSON(w, http.StatusOK, result)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *NoteHandler) Trash(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.Trash(platform.CurrentProfileID(r))
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}
