package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	"backend/internal/platform/files"
)

// Общий чат компании видят и пишут все участники компании.

// Возвращает сообщения общего чата компании по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID; q — только с этим текстом.
func (s *ChatService) ListCompanyMessages(profileID, companyID, afterID, beforeID int64, q string, limit int) ([]*models.CompanyMessage, error) {
	// проверяем, что профиль — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения компании
	return s.companyMessageRepo.List(companyID, afterID, beforeID, q, limit)
}

// Отправляет сообщение в общий чат компании. upload — nil, если файла нет.
func (s *ChatService) SendCompanyMessage(profileID, companyID int64, text string, upload *files.Upload) (*models.CompanyMessage, error) {
	// проверяем, что профиль — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	message := &models.CompanyMessage{
		CompanyID: companyID,
		AuthorID:  profileID,
		Text:      text,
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
	err = s.companyMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// Открывает файл сообщения общего чата. Закрыть после чтения обязательно.
func (s *ChatService) GetCompanyMessageFile(profileID, companyID, messageID int64) (string, string, io.ReadCloser, error) {
	// проверяем, что профиль — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return "", "", nil, err
	}

	// получаем сообщение по id
	message, err := s.companyMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	// сообщение из другой компании или без файла — как будто его нет
	if message.CompanyID != companyID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	// открываем файл
	file, reader, err := s.files.Get(*message.FileID)
	if err != nil {
		return "", "", nil, err
	}

	return file.Name, file.Type, reader, nil
}
