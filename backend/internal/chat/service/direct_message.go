package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
)

// Личные сообщения: написать можно любому пользователю, кроме себя.
// Переписку видят только двое — profileID и его собеседник otherID.
// Собеседник удалил аккаунт — историю читать можно, писать ему — нет.

// Возвращает сообщения переписки с otherID по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID.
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

// Отправляет личное сообщение пользователю otherID. upload — nil, если файла нет.
func (s *ChatService) SendDirectMessage(profileID, otherID int64, text string, upload *filemodels.Upload) (*models.DirectMessage, error) {
	// самому себе не пишем
	if profileID == otherID {
		return nil, ErrSelfMessage
	}

	// проверяем, что получатель есть; удалил аккаунт — 404
	_, err := s.userService.GetProfile(otherID)
	if err != nil {
		return nil, err
	}

	message := &models.DirectMessage{
		AuthorID:    profileID,
		RecipientID: otherID,
		Text:        text,
	}

	if err := s.saveAttachment(profileID, upload, &message.Attachment); err != nil {
		return nil, err
	}

	// сохраняем сообщение в бд
	err = s.directMessageRepo.Create(message)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// Открывает файл личного сообщения. Закрыть после чтения обязательно.
func (s *ChatService) GetDirectMessageFile(profileID, otherID, messageID int64) (string, string, io.ReadCloser, error) {
	// получаем сообщение по id
	message, err := s.directMessageRepo.GetByID(messageID)
	if err != nil {
		return "", "", nil, err
	}

	// сообщение не из этой переписки или без файла — как будто его нет
	inDialog := (message.AuthorID == profileID && message.RecipientID == otherID) ||
		(message.AuthorID == otherID && message.RecipientID == profileID)
	if !inDialog || message.FileID == nil {
		return "", "", nil, sql.ErrNoRows
	}

	return s.openAttachment(*message.FileID)
}
