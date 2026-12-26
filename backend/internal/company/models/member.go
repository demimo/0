package models

import "time"

type Member struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	ProfileID int64     `json:"profile_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (m *Member) IsAdmin() bool {
	return m.Role == "owner" || m.Role == "admin"
}
