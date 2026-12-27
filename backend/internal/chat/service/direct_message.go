package service

import (
	"database/sql"

	"backend/internal/chat/models"
)

func (s *ChatService) ListDirectMessages(profileID, otherID, afterID, beforeID int64, limit int) ([]*models.DirectMessage, error) {
	messages, err := s.directMessageRepo.List(profileID, otherID, afterID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	if err := loadAttachments(s.fileService, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *ChatService) SendDirectMessage(profileID, otherID int64, text, uploadID string) (*models.DirectMessage, error) {

	if profileID == otherID {
		return nil, ErrSelfMessage
	}

	_, err := s.userService.GetProfile(otherID)
	if err != nil {
		return nil, err
	}

	message := &models.DirectMessage{
		AuthorID:    profileID,
		RecipientID: otherID,
		Text:        text,
	}

	err = s.saveMessage(profileID, uploadID, &message.Attachment, func(tx *sql.Tx) error {
		return s.directMessageRepo.Create(tx, message)
	})
	if err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) GetDirectMessageFile(profileID, otherID, messageID int64) (string, error) {

	message, err := s.directMessageRepo.GetByID(messageID)
	if err != nil {
		return "", err
	}

	inDialog := (message.AuthorID == profileID && message.RecipientID == otherID) ||
		(message.AuthorID == otherID && message.RecipientID == profileID)
	if !inDialog || message.FileID == nil {
		return "", sql.ErrNoRows
	}

	return s.fileService.DownloadURL(*message.FileID)
}
