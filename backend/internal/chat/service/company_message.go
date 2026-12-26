package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

// Общий чат компании видят и пишут все участники компании.

// Возвращает сообщения общего чата компании по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID.
func (s *ChatService) ListCompanyMessages(profileID, companyID, afterID, beforeID int64, limit int) ([]*models.CompanyMessage, error) {
	// проверяем, что профиль — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// получаем сообщения компании
	messages, err := s.companyMessageRepo.List(companyID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

// Отправляет сообщение в общий чат компании. upload — nil, если файла нет.
func (s *ChatService) SendCompanyMessage(profileID, companyID int64, text string, upload *filemodels.Upload) (*models.CompanyMessage, error) {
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

	if err := s.saveAttachment(profileID, upload, &message.Attachment); err != nil {
		return nil, err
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

	return s.openAttachment(*message.FileID)
}
