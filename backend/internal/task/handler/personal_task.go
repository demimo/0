package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *TaskHandler) CreatePersonalTask(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		platform.BadRequest(w, "нужен title")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.CreatePersonalTask(profileID, title, req.Description)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, task)
}

func (h *TaskHandler) ListPersonalTasks(w http.ResponseWriter, r *http.Request) {

	beforeID, err := platform.QueryID(r, "before_id")
	if err != nil {
		platform.BadRequest(w, "неверный before_id")
		return
	}

	limit, err := platform.Limit(r)
	if err != nil {
		platform.BadRequest(w, "неверный limit")
		return
	}

	profileID := platform.CurrentProfileID(r)

	list, err := h.taskService.ListPersonalTasks(profileID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *TaskHandler) GetPersonalTask(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, task)
}

func (h *TaskHandler) UpdatePersonalTask(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		platform.BadRequest(w, "title не может быть пустым")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.UpdatePersonalTask(profileID, taskID, req.Title, req.Description, req.Status)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, task)
}

func (h *TaskHandler) DeletePersonalTask(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	err = h.taskService.DeletePersonalTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
