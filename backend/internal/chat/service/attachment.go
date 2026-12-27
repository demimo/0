package service

import (
	"database/sql"

	"backend/internal/chat/models"
	filemodels "backend/internal/file/models"
	fileservice "backend/internal/file/service"
)

func (s *ChatService) saveMessage(profileID int64, uploadID string, attachment *models.Attachment, create func(*sql.Tx) error) error {
	if uploadID == "" {
		return create(nil)
	}
	return s.fileService.SaveLinked(profileID, uploadID, func(tx *sql.Tx, file *filemodels.File) error {
		attachment.SetAttachment(file)
		return create(tx)
	})
}

type attachmentTarget interface {
	AttachmentID() *int64
	SetAttachment(*filemodels.File)
}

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
