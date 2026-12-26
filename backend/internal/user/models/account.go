package models

import "time"

type Account struct {
	ID           int64     `json:"id"`
	Login        string    `json:"login"`
	PasswordHash string    `json:"-"`
	SecretCode   string    `json:"secret_code"`
	CreatedAt    time.Time `json:"created_at"`
}
