package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	"backend/internal/platform/files"
)

// Сообщения личной задачи видит и пишет только автор задачи (решает сервис задач).

// Возвращает сообщения личной задачи по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID; q — только с этим текстом.
func (s *ChatService) ListPersonalTaskMessages(profileID, taskID, afterID, beforeID int64, q string, limit int) ([]*models.PersonalTaskMessage, error) {
	// проверяем, что задача своя
	_, err := s.taskService.GetPersonalTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения задачи
	return s.personalTaskMessageRepo.List(taskID, afterID, beforeID, q, limit)
}

// Отправляет сообщение в личную задачу. upload — nil, если файла нет.
func (s *ChatService) SendPersonalTaskMessage(profileID, taskID int64, text string, upload *files.Upload) (*models.PersonalTaskMessage, error) {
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

	// есть файл — сохраняем его в хранилище файлов
	if upload != nil {
		file, err := s.files.Save(profileID, *upload)
		if err != nil {
			return nil, err
		}
		message.FileID = &file.ID
		message.FileName = file.Name
		message.FileType = file.Type
		message.FileSize = file.Size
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

	// открываем файл
	file, reader, err := s.files.Get(*message.FileID)
	if err != nil {
		return "", "", nil, err
	}

	return file.Name, file.Type, reader, nil
}
