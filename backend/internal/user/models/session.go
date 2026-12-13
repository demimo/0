package models

import "time"

// Session — сессия входа с одного устройства (Account 1:N Session).
type Session struct {
	ID        int64     `json:"id"`
	Token     string    `json:"-"` // отдаётся только в куке
	AccountID int64     `json:"account_id"`
	ProfileID int64     `json:"-"` // профиль аккаунта; запоминаем при входе, чтобы не искать на каждом запросе
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"` // время входа
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"` // сессия, с которой пришёл запрос; в БД не хранится
}
