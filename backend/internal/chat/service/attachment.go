package service

import (
	"io"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
	fileservice "backend/internal/file/service"
)

func (s *ChatService) saveAttachment(profileID int64, upload *filemodels.Upload, attachment *models.Attachment) error {
	if upload == nil {
		return nil
	}

	file, err := s.fileService.Save(profileID, *upload)
	if err != nil {
		return err
	}
	attachment.SetAttachment(file)
	return nil
}

// Вызывается после проверки доступа к сообщению.
func (s *ChatService) openAttachment(id int64) (string, string, io.ReadCloser, error) {
	file, reader, err := s.fileService.Open(id)
	if err != nil {
		return "", "", nil, err
	}
	return file.Name, file.Type, reader, nil
}

// И сообщение, и строка списка переписок могут показывать вложение.
type attachmentTarget interface {
	AttachmentID() *int64
	SetAttachment(*filemodels.File)
}

// Для всех вложений страницы нужен один запрос к модулю file, без чтения байтов.
func loadAttachments[T attachmentTarget](service *fileservice.FileService, items []T) error {
	var ids []int64
	for _, item := range items {
		if id := item.AttachmentID(); id != nil {
			ids = append(ids, *id)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	files, err := service.ListByIDs(ids)
	if err != nil {
		return err
	}
	for _, item := range items {
		if id := item.AttachmentID(); id != nil {
			if file := files[*id]; file != nil {
				item.SetAttachment(file)
			}
		}
	}
	return nil
}
