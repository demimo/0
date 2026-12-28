package service

import (
	companyservice "backend/internal/company/service"
	"backend/internal/task/models"
	"backend/internal/task/repository"
)

type TaskService struct {
	messages         TaskMessages
	companyTaskRepo  *repository.CompanyTaskRepo
	personalTaskRepo *repository.PersonalTaskRepo
	companyService   *companyservice.CompanyService
}

func NewTaskService(
	companyTaskRepo *repository.CompanyTaskRepo,
	personalTaskRepo *repository.PersonalTaskRepo,
	companyService *companyservice.CompanyService,
) *TaskService {
	return &TaskService{
		companyTaskRepo:  companyTaskRepo,
		personalTaskRepo: personalTaskRepo,
		companyService:   companyService,
	}
}

func updateTask(task *models.Task, changes models.Changes, save func(*models.Task) error) (*models.Task, error) {
	if changes.Status != nil {
		switch *changes.Status {
		case "new", "in_progress", "done":
			task.Status = *changes.Status
		default:
			return nil, ErrBadStatus
		}
	}
	if changes.Title != nil {
		task.Title = *changes.Title
	}
	if changes.Description != nil {
		task.Description = *changes.Description
	}
	return task, save(task)
}
