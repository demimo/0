package models

import "time"

// CompanyTaskMessage — сообщение в задаче компании.
// TaskID и AuthorID — id из других модулей (задача компании и профиль).
type CompanyTaskMessage struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	AuthorID int64  `json:"author_id"` // профиль автора
	Text     string `json:"text"`
	// прикреплённый файл из модуля file; нет файла — nil и полей file_* в ответе нет
	FileID    *int64    `json:"-"`
	FileName  string    `json:"file_name,omitempty"`
	FileType  string    `json:"file_type,omitempty"`
	FileSize  int64     `json:"file_size,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
