package models

import filemodels "backend/internal/file/models"

// Attachment содержит ссылку на файл. Остальные поля нужны только для ответа API.
type Attachment struct {
	FileID   *int64 `json:"-"`
	FileName string `json:"file_name,omitempty"`
	FileType string `json:"file_type,omitempty"`
	FileSize int64  `json:"file_size,omitempty"`
}

func (a *Attachment) AttachmentID() *int64 {
	return a.FileID
}

func (a *Attachment) SetAttachment(file *filemodels.File) {
	a.FileID = &file.ID
	a.FileName = file.Name
	a.FileType = file.Type
	a.FileSize = file.Size
}
