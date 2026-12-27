package service

import (
	"database/sql"

	"backend/internal/chat/models"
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

func (s *ChatService) SendCompanyMessage(profileID, companyID int64, text, uploadID string) (*models.CompanyMessage, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	message := &models.CompanyMessage{
		CompanyID: companyID,
		AuthorID:  profileID,
		Text:      text,
	}

	err = s.saveMessage(profileID, uploadID, &message.Attachment, func(tx *sql.Tx) error {
		return s.companyMessageRepo.Create(tx, message)
	})
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetCompanyMessageFile(profileID, companyID, messageID int64) (string, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return "", err
	}

	message, err := s.companyMessageRepo.GetByID(messageID)
	if err != nil {
		return "", err
	}

	if message.CompanyID != companyID || message.FileID == nil {
		return "", sql.ErrNoRows
	}

	return s.fileService.DownloadURL(*message.FileID)
}
