package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

// Сообщения задачи компании видят и пишут все участники её компании (решает сервис задач).

// Возвращает сообщения задачи компании по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID.
func (s *ChatService) ListCompanyTaskMessages(profileID, taskID, afterID, beforeID int64, limit int) ([]*models.CompanyTaskMessage, error) {
	// проверяем, что профиль видит задачу
	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения задачи
	messages, err := s.companyTaskMessageRepo.List(taskID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

// Отправляет сообщение в задачу компании. upload — nil, если файла нет.
func (s *ChatService) SendCompanyTaskMessage(profileID, taskID int64, text string, upload *filemodels.Upload) (*models.CompanyTaskMessage, error) {
	// проверяем, что профиль видит задачу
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

	// сохраняем сообщение в бд
	err = s.companyTaskMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// Открывает файл сообщения задачи компании. Закрыть после чтения обязательно.
func (s *ChatService) GetCompanyTaskMessageFile(profileID, taskID, messageID int64) (string, string, io.ReadCloser, error) {
	// проверяем, что профиль видит задачу
	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return "", "", nil, err
	}

	// получаем сообщение по id
	message, err := s.companyTaskMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	// сообщение из другой задачи или без файла — как будто его нет
	if message.TaskID != taskID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
