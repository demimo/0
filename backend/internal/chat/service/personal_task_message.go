package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

// Сообщения личной задачи видит и пишет только автор задачи (решает сервис задач).

// Возвращает сообщения личной задачи по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID.
func (s *ChatService) ListPersonalTaskMessages(profileID, taskID, afterID, beforeID int64, limit int) ([]*models.PersonalTaskMessage, error) {
	// проверяем, что задача своя
	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения задачи
	messages, err := s.personalTaskMessageRepo.List(taskID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

// Отправляет сообщение в личную задачу. upload — nil, если файла нет.
func (s *ChatService) SendPersonalTaskMessage(profileID, taskID int64, text string, upload *filemodels.Upload) (*models.PersonalTaskMessage, error) {
	// проверяем, что задача своя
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

	// сохраняем сообщение в бд
	err = s.personalTaskMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// Открывает файл сообщения личной задачи. Закрыть после чтения обязательно.
func (s *ChatService) GetPersonalTaskMessageFile(profileID, taskID, messageID int64) (string, string, io.ReadCloser, error) {
	// проверяем, что задача своя
	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return "", "", nil, err
	}

	// получаем сообщение по id
	message, err := s.personalTaskMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	// сообщение из другой задачи или без файла — как будто его нет
	if message.TaskID != taskID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
