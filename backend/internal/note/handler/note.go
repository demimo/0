package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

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
	list, err := h.repo.List(platform.CurrentProfileID(r), beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, list)
}

func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.ContainsRune(req.Content, 0) {
		platform.BadRequest(w, "неверное содержимое заметки")
		return
	}
	note, err := h.repo.Create(platform.CurrentProfileID(r), req.Content)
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
	platform.WriteJSON(w, http.StatusOK, note)
}

func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	var req struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Title == nil && req.Content == nil) {
		platform.BadRequest(w, "нужно передать title или content")
		return
	}
	if req.Title != nil {
		*req.Title = strings.TrimSpace(*req.Title)
		if *req.Title == "" || utf8.RuneCountInString(*req.Title) > 120 || strings.ContainsAny(*req.Title, "\r\n\x00") {
			platform.BadRequest(w, "название должно содержать от 1 до 120 символов в одну строку")
			return
		}
	}
	if req.Content != nil && strings.ContainsRune(*req.Content, 0) {
		platform.BadRequest(w, "неверное содержимое заметки")
		return
	}
	note, err := h.repo.Update(platform.CurrentProfileID(r), id, req.Title, req.Content)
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
	if err := h.repo.Delete(platform.CurrentProfileID(r), id); err != nil {
		platform.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
