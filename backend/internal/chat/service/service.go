package service

import (
	"backend/internal/chat/repository"
	companyservice "backend/internal/company/service"
	fileservice "backend/internal/file/service"
	taskservice "backend/internal/task/service"
	userservice "backend/internal/user/service"
)

type ChatService struct {
	companyTaskMessageRepo  *repository.CompanyTaskMessageRepo
	personalTaskMessageRepo *repository.PersonalTaskMessageRepo
	companyMessageRepo      *repository.CompanyMessageRepo
	directMessageRepo       *repository.DirectMessageRepo
	taskService             *taskservice.TaskService
	companyService          *companyservice.CompanyService
	userService             *userservice.UserService
	fileService             *fileservice.FileService
}

func NewChatService(
	companyTaskMessageRepo *repository.CompanyTaskMessageRepo,
	personalTaskMessageRepo *repository.PersonalTaskMessageRepo,
	companyMessageRepo *repository.CompanyMessageRepo,
	directMessageRepo *repository.DirectMessageRepo,
	taskService *taskservice.TaskService,
	companyService *companyservice.CompanyService,
	userService *userservice.UserService,
	fileService *fileservice.FileService,
) *ChatService {
	return &ChatService{
		companyTaskMessageRepo:  companyTaskMessageRepo,
		personalTaskMessageRepo: personalTaskMessageRepo,
		companyMessageRepo:      companyMessageRepo,
		directMessageRepo:       directMessageRepo,
		taskService:             taskService,
		companyService:          companyService,
		userService:             userService,
		fileService:             fileService,
	}
}
