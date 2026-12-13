package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

// POST /companies/{id}/tasks: поставить задачу в компании.
func (h *TaskHandler) CreateCompanyTask(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем тело запроса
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

	// проверяем обязательные поля
	title := strings.TrimSpace(req.Title)
	if title == "" || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужны title и responsible_id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.CreateCompanyTask(profileID, companyID, req.ResponsibleID, title, req.Description)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём созданную задачу
	platform.WriteJSON(w, 201, task)
}

// GET /companies/{id}/tasks?before_id=ID&limit=N: задачи компании, новые первыми.
// before_id — id последней уже полученной задачи; без него — с самой новой.
func (h *TaskHandler) ListCompanyTasks(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// получаем, с какой задачи отдавать
	beforeID, err := platform.QueryID(r, "before_id")
	if err != nil {
		platform.BadRequest(w, "неверный before_id")
		return
	}

	// получаем, сколько задач отдать
	limit, err := platform.Limit(r)
	if err != nil {
		platform.BadRequest(w, "неверный limit")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	list, err := h.taskService.ListCompanyTasks(profileID, companyID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём список задач
	platform.WriteJSON(w, 200, list)
}

// GET /company-tasks/{id}: задача компании.
func (h *TaskHandler) GetCompanyTask(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём задачу
	platform.WriteJSON(w, 200, task)
}

// PUT /company-tasks/{id}: поменять название, описание, статус.
func (h *TaskHandler) UpdateCompanyTask(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем тело запроса; поле не передано — не меняется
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

	// название нельзя сделать пустым
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		platform.BadRequest(w, "title не может быть пустым")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.UpdateCompanyTask(profileID, taskID, req.Title, req.Description, req.Status)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённую задачу
	platform.WriteJSON(w, 200, task)
}

// DELETE /company-tasks/{id}: удалить задачу компании.
func (h *TaskHandler) DeleteCompanyTask(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	err = h.taskService.DeleteCompanyTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

// PUT /company-tasks/{id}/responsible: назначить другого ответственного.
func (h *TaskHandler) ChangeResponsible(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем тело запроса
	var req struct {
		ResponsibleID int64 `json:"responsible_id"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.ResponsibleID == 0 {
		platform.BadRequest(w, "нужен responsible_id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.ChangeResponsible(profileID, taskID, req.ResponsibleID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённую задачу
	platform.WriteJSON(w, 200, task)
}
