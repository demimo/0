package models

type File struct {
	ID       int64  `json:"id"`
	Key      string `json:"-"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Size     int64  `json:"size"`
	AuthorID int64  `json:"author_id"`
}
