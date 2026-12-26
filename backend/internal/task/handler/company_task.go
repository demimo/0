package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *TaskHandler) CreateCompanyTask(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	var req struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		ResponsibleID int64  `json:"responsible_id"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужны title и responsible_id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.CreateCompanyTask(profileID, companyID, req.ResponsibleID, title, req.Description)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, task)
}

func (h *TaskHandler) ListCompanyTasks(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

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

	list, err := h.taskService.ListCompanyTasks(profileID, companyID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *TaskHandler) GetCompanyTask(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, task)
}

func (h *TaskHandler) UpdateCompanyTask(w http.ResponseWriter, r *http.Request) {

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

	task, err := h.taskService.UpdateCompanyTask(profileID, taskID, req.Title, req.Description, req.Status)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, task)
}

func (h *TaskHandler) DeleteCompanyTask(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	err = h.taskService.DeleteCompanyTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

func (h *TaskHandler) ChangeResponsible(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	var req struct {
		ResponsibleID int64 `json:"responsible_id"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужен responsible_id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	task, err := h.taskService.ChangeResponsible(profileID, taskID, req.ResponsibleID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, task)
}
