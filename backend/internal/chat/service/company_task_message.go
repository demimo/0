package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

func (s *ChatService) ListCompanyTaskMessages(profileID, taskID, afterID, beforeID int64, limit int) ([]*models.CompanyTaskMessage, error) {

	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	messages, err := s.companyTaskMessageRepo.List(taskID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *ChatService) SendCompanyTaskMessage(profileID, taskID int64, text string, upload *filemodels.Upload) (*models.CompanyTaskMessage, error) {

	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	message := &models.CompanyTaskMessage{
		TaskID:   taskID,
		AuthorID: profileID,
		Text:     text,
	}

	if err := s.saveAttachment(profileID, upload, &message.Attachment); err != nil {
		return nil, err
	}

	err = s.companyTaskMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetCompanyTaskMessageFile(profileID, taskID, messageID int64) (string, string, io.ReadCloser, error) {

	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return "", "", nil, err
	}

	message, err := s.companyTaskMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	if message.TaskID != taskID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
