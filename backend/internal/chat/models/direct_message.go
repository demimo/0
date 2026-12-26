package models

import "time"

type DirectMessage struct {
	ID          int64  `json:"id"`
	AuthorID    int64  `json:"author_id"`
	RecipientID int64  `json:"recipient_id"`
	Text        string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
