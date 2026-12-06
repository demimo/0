package models

import "time"

// Profile — публичные данные пользователя, связан с Account 1:1.
type Profile struct {
	ID          int64  `json:"id"`
	AccountID   int64  `json:"account_id"`
	DisplayName string `json:"display_name"`
	// id картинки аватара; нет аватара — поля avatar_id в ответе нет.
	// Сама картинка — GET /profiles/{id}/avatar
	AvatarFileID *int64    `json:"avatar_id,omitempty"`
	Bio          string    `json:"bio,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}
