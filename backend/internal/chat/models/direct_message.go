package models

import "time"

// DirectMessage — личное сообщение: AuthorID пишет RecipientID.
// AuthorID и RecipientID — id профилей из модуля user.
type DirectMessage struct {
	ID          int64  `json:"id"`
	AuthorID    int64  `json:"author_id"`    // профиль автора
	RecipientID int64  `json:"recipient_id"` // профиль получателя
	Text        string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
