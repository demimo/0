package models

import "time"

// PersonalTask — личная задача: видит и меняет только автор.
// Ответственного нет — это всегда сам автор.
type PersonalTask struct {
	ID          int64     `json:"id"`
	AuthorID    int64     `json:"author_id"` // профиль автора
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // "new", "in_progress", "done"
	CreatedAt   time.Time `json:"created_at"`
}
