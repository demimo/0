package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

func (s *ChatService) ListPersonalTaskMessages(profileID, taskID, afterID, beforeID int64, limit int) ([]*models.PersonalTaskMessage, error) {

	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	messages, err := s.personalTaskMessageRepo.List(taskID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *ChatService) SendPersonalTaskMessage(profileID, taskID int64, text string, upload *filemodels.Upload) (*models.PersonalTaskMessage, error) {

	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	message := &models.PersonalTaskMessage{
		TaskID:   taskID,
		AuthorID: profileID,
		Text:     text,
	}

	if err := s.saveAttachment(profileID, upload, &message.Attachment); err != nil {
		return nil, err
	}

	err = s.personalTaskMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetPersonalTaskMessageFile(profileID, taskID, messageID int64) (string, string, io.ReadCloser, error) {

	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return "", "", nil, err
	}

	message, err := s.personalTaskMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	if message.TaskID != taskID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
