package models

import "time"

type CompanyMessage struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"company_id"`
	AuthorID  int64  `json:"author_id"`
	Text      string `json:"text"`
	Attachment
	CreatedAt time.Time `json:"created_at"`
}
