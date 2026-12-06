package models

import "time"

// Member — участник компании (Company 1:N Member).
// ProfileID — id публичного профиля из модуля user; аккаунты модулю компаний не нужны.
type Member struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	ProfileID int64     `json:"profile_id"`
	Role      string    `json:"role"`       // "owner" — владелец, "admin" — админ, "member" — участник
	CreatedAt time.Time `json:"created_at"` // время вступления
}

// Владелец или админ — тот, кто управляет участниками и кодом компании.
func (m *Member) IsAdmin() bool {
	return m.Role == "owner" || m.Role == "admin"
}
