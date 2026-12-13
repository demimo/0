package models

import "time"

// CompanyMessage — сообщение в общем чате компании.
// CompanyID и AuthorID — id из других модулей (компания и профиль).
type CompanyMessage struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"company_id"`
	AuthorID  int64  `json:"author_id"` // профиль автора
	Text      string `json:"text"`
	// прикреплённый файл из модуля file; нет файла — nil и полей file_* в ответе нет
	FileID    *int64    `json:"-"`
	FileName  string    `json:"file_name,omitempty"`
	FileType  string    `json:"file_type,omitempty"`
	FileSize  int64     `json:"file_size,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
