package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
	"backend/internal/task/models"
	"backend/internal/task/service"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

func (h *TaskHandler) CreateCompanyTask(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	var req struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		ResponsibleID int64  `json:"responsible_id"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужны title и responsible_id")
		return
	}
	task, err := h.taskService.CreateCompanyTask(profileID, companyID, req.ResponsibleID, title, req.Description)
	platform.Respond(w, http.StatusCreated, task, err)
}

func (h *TaskHandler) CreatePersonalTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		platform.BadRequest(w, "нужен title")
		return
	}
	task, err := h.taskService.CreatePersonalTask(platform.CurrentProfileID(r), title, req.Description)
	platform.Respond(w, http.StatusCreated, task, err)
}

func (h *TaskHandler) ListCompanyTasks(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	before, limit, ok := platform.ReadPage(w, r)
	if !ok {
		return
	}
	list, err := h.taskService.ListCompanyTasks(profileID, companyID, before, limit)
	platform.Respond(w, http.StatusOK, list, err)
}

func (h *TaskHandler) ListPersonalTasks(w http.ResponseWriter, r *http.Request) {
	before, limit, ok := platform.ReadPage(w, r)
	if !ok {
		return
	}
	list, err := h.taskService.ListPersonalTasks(platform.CurrentProfileID(r), before, limit)
	platform.Respond(w, http.StatusOK, list, err)
}

func Update(update func(int64, int64, models.Changes) (*models.Task, error)) http.HandlerFunc {
	return platform.WithID(func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		var changes models.Changes
		if !platform.ReadJSON(w, r, &changes) {
			return
		}
		if changes.Title != nil && strings.TrimSpace(*changes.Title) == "" {
			platform.BadRequest(w, "title не может быть пустым")
			return
		}
		task, err := update(profileID, id, changes)
		platform.Respond(w, http.StatusOK, task, err)
	})
}

func (h *TaskHandler) ChangeResponsible(w http.ResponseWriter, r *http.Request, profileID, taskID int64) {
	var req struct {
		ResponsibleID int64 `json:"responsible_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужен responsible_id")
		return
	}
	task, err := h.taskService.ChangeResponsible(profileID, taskID, req.ResponsibleID)
	platform.Respond(w, http.StatusOK, task, err)
}
