package service

import (
	companyservice "backend/internal/company/service"
	"backend/internal/task/repository"
)

// TaskService — вся логика модуля task.
// Задачи компании — в company_task.go, личные — в personal_task.go.
type TaskService struct {
	companyTaskRepo  *repository.CompanyTaskRepo
	personalTaskRepo *repository.PersonalTaskRepo
	companyService   *companyservice.CompanyService // сервис модуля company: роль профиля в компании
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
