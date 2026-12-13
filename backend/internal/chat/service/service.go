package service

import (
	"backend/internal/chat/repository"
	companyservice "backend/internal/company/service"
	"backend/internal/platform/files"
	taskservice "backend/internal/task/service"
	userservice "backend/internal/user/service"
)

// ChatService — вся логика модуля chat.
// Сообщения задач компании — в company_task_message.go, личных задач —
// в personal_task_message.go, общего чата компании — в company_message.go,
// личные сообщения между пользователями — в direct_message.go,
// список всех переписок — в chat.go.
//
// К сообщению можно прикрепить один файл; хранит его platform/files.
// Скачать файл может тот, кто видит сообщение.
type ChatService struct {
	companyTaskMessageRepo  *repository.CompanyTaskMessageRepo
	personalTaskMessageRepo *repository.PersonalTaskMessageRepo
	companyMessageRepo      *repository.CompanyMessageRepo
	directMessageRepo       *repository.DirectMessageRepo
	taskService             *taskservice.TaskService       // сервис модуля task: видит ли профиль задачу
	companyService          *companyservice.CompanyService // сервис модуля company: участник ли профиль
	userService             *userservice.UserService       // сервис модуля user: есть ли получатель
	files                   *files.Files                   // хранение файлов: сохранить, получить, удалить
}

func NewChatService(
	companyTaskMessageRepo *repository.CompanyTaskMessageRepo,
	personalTaskMessageRepo *repository.PersonalTaskMessageRepo,
	companyMessageRepo *repository.CompanyMessageRepo,
	directMessageRepo *repository.DirectMessageRepo,
	taskService *taskservice.TaskService,
	companyService *companyservice.CompanyService,
	userService *userservice.UserService,
	files *files.Files,
) *ChatService {
	return &ChatService{
		companyTaskMessageRepo:  companyTaskMessageRepo,
		personalTaskMessageRepo: personalTaskMessageRepo,
		companyMessageRepo:      companyMessageRepo,
		directMessageRepo:       directMessageRepo,
		taskService:             taskService,
		companyService:          companyService,
		userService:             userService,
		files:                   files,
	}
}
