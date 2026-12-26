package models

import "time"

type Profile struct {
	ID          int64  `json:"id"`
	AccountID   int64  `json:"account_id"`
	DisplayName string `json:"display_name"`

	AvatarFileID *int64    `json:"avatar_id,omitempty"`
	Bio          string    `json:"bio,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}
