package models

import "time"

// Chat — переписка в списке «Сообщения»: где она и какое в ней последнее сообщение.
type Chat struct {
	// "company" — общий чат компании, "company_task" — задача компании,
	// "personal_task" — личная задача, "direct" — личная переписка с пользователем
	Kind     string `json:"kind"`
	ID       int64  `json:"id"`                 // id компании, задачи или профиля собеседника
	Title    string `json:"title"`              // название компании или задачи, имя собеседника
	Subtitle string `json:"subtitle,omitempty"` // у задачи компании — название компании
	// последнее сообщение; сообщений нет — полей last_* в ответе нет
	LastAuthorID *int64     `json:"last_author_id,omitempty"`
	LastText     string     `json:"last_text,omitempty"`
	LastFileName string     `json:"last_file_name,omitempty"`
	LastAt       *time.Time `json:"last_at,omitempty"`
}
