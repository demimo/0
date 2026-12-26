package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

func (s *ChatService) ListCompanyMessages(profileID, companyID, afterID, beforeID int64, limit int) ([]*models.CompanyMessage, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	messages, err := s.companyMessageRepo.List(companyID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *ChatService) SendCompanyMessage(profileID, companyID int64, text string, upload *filemodels.Upload) (*models.CompanyMessage, error) {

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

	err = s.companyMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetCompanyMessageFile(profileID, companyID, messageID int64) (string, string, io.ReadCloser, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return "", "", nil, err
	}

	message, err := s.companyMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	if message.CompanyID != companyID || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
