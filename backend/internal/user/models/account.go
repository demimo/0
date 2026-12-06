package models

import "time"

// Account — учётная запись пользователя (вход по логину и паролю).
type Account struct {
	ID           int64     `json:"id"`
	Login        string    `json:"login"`
	PasswordHash string    `json:"-"`
	SecretCode   string    `json:"secret_code"` // код для присоединения к компаниям; аккаунт видит только владелец
	CreatedAt    time.Time `json:"created_at"`
}
