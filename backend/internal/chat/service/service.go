package service

import (
	"database/sql"

	"backend/internal/chat/models"
	"backend/internal/chat/repository"
	companyservice "backend/internal/company/service"
	filemodels "backend/internal/file/models"
	fileservice "backend/internal/file/service"
	taskservice "backend/internal/task/service"
	userservice "backend/internal/user/service"
)

type ChatService struct {
	repo           *repository.ChatRepo
	taskService    *taskservice.TaskService
	companyService *companyservice.CompanyService
	userService    *userservice.UserService
	fileService    *fileservice.FileService
}

func NewChatService(repo *repository.ChatRepo, tasks *taskservice.TaskService, companies *companyservice.CompanyService,
	users *userservice.UserService, files *fileservice.FileService) *ChatService {
	return &ChatService{repo, tasks, companies, users, files}
}

func (s *ChatService) ListChats(profileID int64) ([]models.Chat, error) {
	return s.repo.ListChats(profileID)
}

func (s *ChatService) checkAccess(kind models.Kind, profileID, id int64) error {
	switch kind {
	case models.Company:
		_, err := s.companyService.GetMember(profileID, id)
		return err
	case models.CompanyTask:
		_, err := s.taskService.GetCompanyTask(profileID, id)
		return err
	case models.Direct:
		// Сохраняем доступ к переписке после удаления собеседника.
		return nil
	default:
		return sql.ErrNoRows
	}
}

func (s *ChatService) List(kind models.Kind, profileID, id, after, before int64, limit int) ([]models.Message, error) {
	if err := s.checkAccess(kind, profileID, id); err != nil {
		return nil, err
	}
	return s.repo.List(kind, profileID, id, after, before, limit)
}

func (s *ChatService) Send(kind models.Kind, profileID, id int64, text, uploadID string) (*models.Message, error) {
	if err := s.checkAccess(kind, profileID, id); err != nil {
		return nil, err
	}
	if kind == models.Direct {
		if profileID == id {
			return nil, ErrSelfMessage
		}
		if _, err := s.userService.GetProfile(id); err != nil {
			return nil, err
		}
	}
	m := &models.Message{AuthorID: profileID, Text: text}
	*m.Target(kind) = id
	if uploadID == "" {
		return m, s.repo.Create(nil, kind, m, nil)
	}
	err := s.fileService.SaveLinked(profileID, uploadID, func(tx *sql.Tx, f *filemodels.File) error {
		m.FileName, m.FileType, m.FileSize = f.Name, f.Type, f.Size
		return s.repo.Create(tx, kind, m, &f.ID)
	})
	return m, err
}

func (s *ChatService) FileURL(kind models.Kind, profileID, id, messageID int64) (string, error) {
	if err := s.checkAccess(kind, profileID, id); err != nil {
		return "", err
	}
	fileID, err := s.repo.FileID(kind, profileID, id, messageID)
	if err != nil {
		return "", err
	}
	return s.fileService.DownloadURL(fileID)
}
