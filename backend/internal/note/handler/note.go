package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/note/models"
	"backend/internal/note/repository"
	"backend/internal/platform"
)

type NoteHandler struct {
	repo *repository.NoteRepo
}

func NewNoteHandler(repo *repository.NoteRepo) *NoteHandler {
	return &NoteHandler{repo: repo}
}

func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	beforeID, err := platform.QueryID(r, "before_id")
	if err != nil || beforeID < 0 {
		platform.BadRequest(w, "неверный before_id")
		return
	}
	limit, err := platform.Limit(r)
	if err != nil {
		platform.BadRequest(w, "неверный limit")
		return
	}
	var folderID *int64
	if r.URL.Query().Has("folder_id") {
		id, err := platform.QueryID(r, "folder_id")
		if err != nil || id < 0 {
			platform.BadRequest(w, "неверный folder_id")
			return
		}
		folderID = &id
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	list, err := h.repo.List(platform.CurrentProfileID(r), beforeID, limit, folderID, query)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.create(w, r, false)
}

func (h *NoteHandler) Upload(w http.ResponseWriter, r *http.Request) {
	h.create(w, r, true)
}

func (h *NoteHandler) create(w http.ResponseWriter, r *http.Request, imported bool) {
	var req struct {
		models.Upload
		FolderID *int64 `json:"folder_id"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		platform.BadRequest(w, "неверные параметры заметки")
		return
	}
	if req.FolderID != nil && *req.FolderID < 1 {
		platform.BadRequest(w, "неверный folder_id")
		return
	}
	note, err := h.repo.Create(platform.CurrentProfileID(r), req.FolderID, req.Upload, imported)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, note)
}

func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	note, err := h.repo.Get(platform.CurrentProfileID(r), id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	platform.WriteJSON(w, http.StatusOK, note)
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\") && utf8.RuneCountInString(name) <= 120 && !strings.ContainsAny(name, "\r\n\x00")
}

func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	var req struct {
		Title *string `json:"title"`
		models.Upload
		IfUpdatedAt *time.Time `json:"if_updated_at"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || (req.Title == nil && req.UploadID == "") {
		platform.BadRequest(w, "нужно передать title или upload_id")
		return
	}
	if req.Title != nil {
		*req.Title = strings.TrimSpace(*req.Title)
		if !validName(*req.Title) {
			platform.BadRequest(w, "название должно содержать от 1 до 120 символов в одну строку")
			return
		}
	}
	note, err := h.repo.Update(platform.CurrentProfileID(r), id, req.Title, req.Upload, req.IfUpdatedAt)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, note)
}

func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	group := models.Destination{Selection: models.Selection{NoteIDs: []int64{id}}}
	if _, err := h.repo.Apply(platform.CurrentProfileID(r), repository.Delete, []models.Destination{group}); err != nil {
		platform.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
