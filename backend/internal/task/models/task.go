package models

import "time"

type Task struct {
	ID            int64     `json:"id"`
	CompanyID     int64     `json:"company_id,omitempty"`
	AuthorID      int64     `json:"author_id"`
	ResponsibleID int64     `json:"responsible_id,omitempty"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type Changes struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}
