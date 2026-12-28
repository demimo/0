package models

import "time"

type Kind string

const (
	Company     Kind = "company"
	CompanyTask Kind = "company_task"
	Direct      Kind = "direct"
)

type Chat struct {
	Kind         Kind       `json:"kind"`
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Subtitle     string     `json:"subtitle,omitempty"`
	LastAuthorID *int64     `json:"last_author_id,omitempty"`
	LastText     string     `json:"last_text,omitempty"`
	LastFileName string     `json:"last_file_name,omitempty"`
	LastAt       *time.Time `json:"last_at,omitempty"`
}

type Message struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id,omitempty"`
	TaskID      int64     `json:"task_id,omitempty"`
	RecipientID int64     `json:"recipient_id,omitempty"`
	AuthorID    int64     `json:"author_id"`
	Text        string    `json:"text"`
	FileName    string    `json:"file_name,omitempty"`
	FileType    string    `json:"file_type,omitempty"`
	FileSize    int64     `json:"file_size,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (m *Message) Target(kind Kind) *int64 {
	switch kind {
	case Company:
		return &m.CompanyID
	case CompanyTask:
		return &m.TaskID
	default:
		return &m.RecipientID
	}
}
