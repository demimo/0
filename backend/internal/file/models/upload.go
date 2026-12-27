package models

import "time"

type Upload struct {
	ID   string
	Name string
	Type string
	Size int64
}

func (u Upload) Key() string {
	return "uploads/" + u.ID
}

type UploadTicket struct {
	ID        string    `json:"upload_id"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}
