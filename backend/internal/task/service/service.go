package service

import (
	companyservice "backend/internal/company/service"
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
