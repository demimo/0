package models

import "time"

// Company — компания.
type Company struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	JoinCode  string    `json:"join_code,omitempty"` // код, по которому пользователь сам вступает в компанию
	CreatedAt time.Time `json:"created_at"`
}
