package models

import "time"

type PersonalTaskMessage struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	AuthorID int64  `json:"author_id"`
	Text     string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
