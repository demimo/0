package models

import (
	"strings"
	"time"
)

const TextType = "text/plain; charset=utf-8"

func Filename(title string, editable bool) string {
	title = strings.NewReplacer("/", "／", "\\", "＼").Replace(title)
	if editable && !strings.HasSuffix(strings.ToLower(title), ".txt") {
		return title + ".txt"
	}
	return title
}

type Upload struct {
	UploadID string  `json:"upload_id"`
	Preview  *string `json:"preview"`
}

type Note struct {
	FileID *int64 `json:"-"`
	FileInfo
	ID          int64     `json:"id"`
	FolderID    *int64    `json:"folder_id"`
	Title       string    `json:"title"`
	DownloadURL string    `json:"download_url,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Summary struct {
	FileInfo
	ID        int64     `json:"id"`
	FolderID  *int64    `json:"folder_id"`
	Title     string    `json:"title"`
	Preview   string    `json:"preview"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FileInfo struct {
	Editable bool    `json:"editable"`
	Filename string  `json:"filename"`
	FileType *string `json:"file_type,omitempty"`
	FileSize *int64  `json:"file_size,omitempty"`
}

type TrashEntry struct {
	Filename   string    `json:"filename,omitempty"`
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Folder     bool      `json:"folder"`
	ParentName *string   `json:"parent_name"`
	FileType   *string   `json:"file_type,omitempty"`
	DeletedAt  time.Time `json:"deleted_at"`
}

type Restored struct {
	Folders []Folder  `json:"folders"`
	Items   []Summary `json:"items"`
}

type Folder struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Name     string `json:"name"`
}

type Selection struct {
	NoteIDs   []int64 `json:"note_ids"`
	FolderIDs []int64 `json:"folder_ids"`
}

type Destination struct {
	Selection
	FolderID *int64 `json:"folder_id"`
}
