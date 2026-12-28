package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type ChatRepo struct {
	db *sql.DB
}

func NewChatRepo(db *sql.DB) *ChatRepo {
	return &ChatRepo{db: db}
}

// В компании виден и пустой чат. Обсуждение задачи появляется только
// у её автора, ответственного и писавших в него участников компании.
func (r *ChatRepo) ListChats(profileID int64) ([]models.Chat, error) {
	rows, err := r.db.Query(`
        WITH mine AS (
            SELECT c.id, c.name, m.created_at AS joined
            FROM companies.members m JOIN companies.companies c ON c.id=m.company_id
            WHERE m.profile_id=$1
        ), dialogs AS (
            SELECT DISTINCT ON (partner) CASE WHEN author_id=$1 THEN recipient_id ELSE author_id END AS partner,
                author_id, text, file_id, created_at
            FROM direct_messages WHERE author_id=$1 OR recipient_id=$1
            ORDER BY partner, id DESC
        ), chats AS (
            SELECT 'company' AS kind, c.id, c.name AS title, '' AS subtitle,
                m.author_id, m.text, m.file_id, m.created_at, c.joined
            FROM mine c LEFT JOIN LATERAL (
                SELECT * FROM company_messages WHERE company_id=c.id ORDER BY id DESC LIMIT 1
            ) m ON true
            UNION ALL
            SELECT 'company_task', t.id, t.title, c.name, m.author_id, m.text, m.file_id, m.created_at, NULL
            FROM mine c JOIN tasks.company_tasks t ON t.company_id=c.id
            JOIN LATERAL (
                SELECT * FROM company_task_messages WHERE task_id=t.id ORDER BY id DESC LIMIT 1
            ) m ON true
            WHERE t.author_id=$1 OR t.responsible_id=$1 OR EXISTS (
                SELECT 1 FROM company_task_messages WHERE task_id=t.id AND author_id=$1
            )
            UNION ALL
            SELECT 'direct', d.partner, COALESCE(p.display_name, 'Удалённый пользователь'), '',
                d.author_id, d.text, d.file_id, d.created_at, NULL
            FROM dialogs d LEFT JOIN users.profiles p ON p.id=d.partner
        )
        SELECT c.kind, c.id, c.title, c.subtitle, c.author_id, COALESCE(c.text,''), COALESCE(f.name,''), c.created_at
        FROM chats c LEFT JOIN files.files f ON f.id=c.file_id
        ORDER BY c.created_at DESC NULLS LAST, c.joined, c.kind, c.id`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Chat{}
	for rows.Next() {
		var c models.Chat
		if err := rows.Scan(&c.Kind, &c.ID, &c.Title, &c.Subtitle, &c.LastAuthorID, &c.LastText, &c.LastFileName, &c.LastAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
