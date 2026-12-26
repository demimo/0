package service

import (
	"backend/internal/chat/repository"
	companyservice "backend/internal/company/service"
	fileservice "backend/internal/file/service"
	taskservice "backend/internal/task/service"
	userservice "backend/internal/user/service"
)

// ChatService — вся логика модуля chat.
// Сообщения задач компании — в company_task_message.go, личных задач —
// в personal_task_message.go, общего чата компании — в company_message.go,
// личные сообщения между пользователями — в direct_message.go,
// список всех переписок — в chat.go.
//
// К сообщению можно прикрепить один файл из модуля file.
// Скачать файл может тот, кто видит сообщение.
type ChatService struct {
	companyTaskMessageRepo  *repository.CompanyTaskMessageRepo
	personalTaskMessageRepo *repository.PersonalTaskMessageRepo
	companyMessageRepo      *repository.CompanyMessageRepo
	directMessageRepo       *repository.DirectMessageRepo
	taskService             *taskservice.TaskService       // сервис модуля task: видит ли профиль задачу
	companyService          *companyservice.CompanyService // сервис модуля company: участник ли профиль
	userService             *userservice.UserService       // сервис модуля user: есть ли получатель
	fileService             *fileservice.FileService       // загрузка и чтение вложений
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
