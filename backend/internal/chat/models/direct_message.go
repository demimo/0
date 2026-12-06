package models

import "time"

// DirectMessage — личное сообщение: AuthorID пишет RecipientID.
// AuthorID и RecipientID — id профилей из модуля user.
type DirectMessage struct {
	ID          int64  `json:"id"`
	AuthorID    int64  `json:"author_id"`    // профиль автора
	RecipientID int64  `json:"recipient_id"` // профиль получателя
	Text        string `json:"text"`
	// прикреплённый файл из модуля file; нет файла — nil и полей file_* в ответе нет
	FileID    *int64    `json:"-"`
	FileName  string    `json:"file_name,omitempty"`
	FileType  string    `json:"file_type,omitempty"`
	FileSize  int64     `json:"file_size,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
