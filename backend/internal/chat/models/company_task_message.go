package models

import "time"

// CompanyTaskMessage — сообщение в задаче компании.
// TaskID и AuthorID — id из других модулей (задача компании и профиль).
type CompanyTaskMessage struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	AuthorID int64  `json:"author_id"` // профиль автора
	Text     string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
