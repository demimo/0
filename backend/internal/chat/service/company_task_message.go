package service

import (
	"database/sql"

	"backend/internal/chat/models"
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

func (s *ChatService) SendCompanyTaskMessage(profileID, taskID int64, text, uploadID string) (*models.CompanyTaskMessage, error) {

	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	message := &models.CompanyTaskMessage{
		TaskID:   taskID,
		AuthorID: profileID,
		Text:     text,
	}

	err = s.saveMessage(profileID, uploadID, &message.Attachment, func(tx *sql.Tx) error {
		return s.companyTaskMessageRepo.Create(tx, message)
	})
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetCompanyTaskMessageFile(profileID, taskID, messageID int64) (string, error) {

	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return "", err
	}

	message, err := s.companyTaskMessageRepo.GetByID(messageID)
	if err != nil {
		return "", err
	}

	if message.TaskID != taskID || message.FileID == nil {
		return "", sql.ErrNoRows
	}

	return s.fileService.DownloadURL(*message.FileID)
}
