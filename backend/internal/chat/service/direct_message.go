package service

import (
	"database/sql"
	"io"

	"backend/internal/chat/models"
	"backend/internal/platform/files"
)

// Личные сообщения: написать можно любому пользователю, кроме себя.
// Переписку видят только двое — profileID и его собеседник otherID.
// Собеседник удалил аккаунт — историю читать можно, писать ему — нет.

// Возвращает сообщения переписки с otherID по порядку отправки, не больше limit:
// новые после afterID, иначе последние до beforeID; q — только с этим текстом.
func (s *ChatService) ListDirectMessages(profileID, otherID, afterID, beforeID int64, q string, limit int) ([]*models.DirectMessage, error) {
	return s.directMessageRepo.List(profileID, otherID, afterID, beforeID, q, limit)
}

// Отправляет личное сообщение пользователю otherID. upload — nil, если файла нет.
func (s *ChatService) SendDirectMessage(profileID, otherID int64, text string, upload *files.Upload) (*models.DirectMessage, error) {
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

	// открываем файл
	file, reader, err := s.files.Get(*message.FileID)
	if err != nil {
		return "", "", nil, err
	}

	return file.Name, file.Type, reader, nil
}
