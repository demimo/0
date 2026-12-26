package models

import "time"

type File struct {
	ID        int64     `json:"id"`
	Key       string    `json:"-"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Size      int64     `json:"size"`
	AuthorID  int64     `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
}
