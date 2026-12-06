package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

// POST /me/tasks: поставить личную задачу.
func (h *TaskHandler) CreatePersonalTask(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// проверяем, что название передано
	title := strings.TrimSpace(req.Title)
	if title == "" {
		platform.BadRequest(w, "нужен title")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.CreatePersonalTask(profileID, title, req.Description)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём созданную задачу
	platform.WriteJSON(w, 201, task)
}

// GET /me/tasks?before_id=ID&limit=N: свои личные задачи, новые первыми.
// before_id — id последней уже полученной задачи; без него — с самой новой.
func (h *TaskHandler) ListPersonalTasks(w http.ResponseWriter, r *http.Request) {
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
	list, err := h.taskService.ListPersonalTasks(profileID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём список задач
	platform.WriteJSON(w, 200, list)
}

// GET /personal-tasks/{id}: своя личная задача.
func (h *TaskHandler) GetPersonalTask(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	task, err := h.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём задачу
	platform.WriteJSON(w, 200, task)
}

// PUT /personal-tasks/{id}: поменять название, описание, статус.
func (h *TaskHandler) UpdatePersonalTask(w http.ResponseWriter, r *http.Request) {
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
	task, err := h.taskService.UpdatePersonalTask(profileID, taskID, req.Title, req.Description, req.Status)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённую задачу
	platform.WriteJSON(w, 200, task)
}

// DELETE /personal-tasks/{id}: удалить свою задачу.
func (h *TaskHandler) DeletePersonalTask(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	err = h.taskService.DeletePersonalTask(profileID, taskID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
