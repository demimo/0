package models

import "time"

// CompanyTask — задача внутри компании.
// CompanyID, AuthorID и ResponsibleID — id из других модулей (компания и профили).
type CompanyTask struct {
	ID            int64     `json:"id"`
	CompanyID     int64     `json:"company_id"`
	AuthorID      int64     `json:"author_id"`      // профиль того, кто поставил задачу
	ResponsibleID int64     `json:"responsible_id"` // профиль ответственного участника компании
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Status        string    `json:"status"` // "new", "in_progress", "done"
	CreatedAt     time.Time `json:"created_at"`
}
