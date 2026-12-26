package models

import "time"

// CompanyMessage — сообщение в общем чате компании.
// CompanyID и AuthorID — id из других модулей (компания и профиль).
type CompanyMessage struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"company_id"`
	AuthorID  int64  `json:"author_id"` // профиль автора
	Text      string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
