package models

import "time"

type Session struct {
	ID        int64     `json:"id"`
	Token     string    `json:"-"`
	AccountID int64     `json:"account_id"`
	ProfileID int64     `json:"-"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}
