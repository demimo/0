package models

import "time"

// PersonalTaskMessage — сообщение в личной задаче.
// TaskID и AuthorID — id из других модулей (личная задача и профиль).
type PersonalTaskMessage struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	AuthorID int64  `json:"author_id"` // профиль автора
	Text     string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
