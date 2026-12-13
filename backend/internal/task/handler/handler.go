package handler

import (
	"backend/internal/task/service"
)

// TaskHandler — все HTTP-обработчики модуля task.
// Задачи компании — в company_task.go, личные — в personal_task.go.
type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}
