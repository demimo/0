package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	"backend/internal/platform/files"
)

// Сообщения задачи компании видят и пишут все участники её компании (решает сервис задач).

// Возвращает сообщения задачи компании по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID; q — только с этим текстом.
func (s *ChatService) ListCompanyTaskMessages(profileID, taskID, afterID, beforeID int64, q string, limit int) ([]*models.CompanyTaskMessage, error) {
	// проверяем, что профиль видит задачу
	_, err := s.taskService.GetCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения задачи
	return s.companyTaskMessageRepo.List(taskID, afterID, beforeID, q, limit)
}

// Отправляет сообщение в задачу компании. upload — nil, если файла нет.
func (s *ChatService) SendCompanyTaskMessage(profileID, taskID int64, text string, upload *files.Upload) (*models.CompanyTaskMessage, error) {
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

	// открываем файл
	file, reader, err := s.files.Get(*message.FileID)
	if err != nil {
		return "", "", nil, err
	}

	return file.Name, file.Type, reader, nil
}
