package models

import (
	"time"

	filemodels "backend/internal/file/models"
)

type Chat struct {
	Kind     string `json:"kind"`
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`

	LastAuthorID *int64     `json:"last_author_id,omitempty"`
	LastText     string     `json:"last_text,omitempty"`
	LastFileID   *int64     `json:"-"`
	LastFileName string     `json:"last_file_name,omitempty"`
	LastAt       *time.Time `json:"last_at,omitempty"`
}

func (c *Chat) AttachmentID() *int64 {
	return c.LastFileID
}

func (c *Chat) SetAttachment(file *filemodels.File) {
	c.LastFileName = file.Name
}
