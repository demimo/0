package repository

import (
	"database/sql"

	"backend/internal/chat/models"
	"backend/internal/platform"
)

// Адресат личного сообщения зависит от направления, а не от того,
// кто открыл диалог. Список и скачивание используют один фильтр.
func dialog(partner string) string {
	return "((author_id=$1 AND recipient_id=" + partner + ") OR (author_id=" + partner + " AND recipient_id=$1))"
}

func (r *ChatRepo) Create(tx *sql.Tx, kind models.Kind, m *models.Message, fileID *int64) error {
	var db platform.RowQuerier = r.db
	if tx != nil {
		db = tx
	}
	var insert string
	switch kind {
	case models.Company:
		insert = "INSERT INTO chats.company_messages (company_id, author_id, text, file_id)"
	case models.CompanyTask:
		insert = "INSERT INTO chats.company_task_messages (task_id, author_id, text, file_id)"
	case models.Direct:
		insert = "INSERT INTO chats.direct_messages (recipient_id, author_id, text, file_id)"
	default:
		return sql.ErrNoRows
	}
	return db.QueryRow(insert+" VALUES ($1,$2,$3,$4) RETURNING id, created_at",
		*m.Target(kind), m.AuthorID, m.Text, fileID).Scan(&m.ID, &m.CreatedAt)
}

func (r *ChatRepo) List(kind models.Kind, profileID, id, after, before int64, limit int) ([]models.Message, error) {
	var source string
	args := []any{id, after, before, limit}
	switch kind {
	case models.Company:
		source = "company_id AS target FROM company_messages WHERE company_id=$1"
	case models.CompanyTask:
		source = "task_id AS target FROM company_task_messages WHERE task_id=$1"
	case models.Direct:
		source = "recipient_id AS target FROM direct_messages WHERE " + dialog("$5")
		args = append(args, profileID)
	default:
		return nil, sql.ErrNoRows
	}
	rows, err := r.db.Query(`
        SELECT m.id, m.target, m.author_id, m.text, m.created_at,
               COALESCE(f.name,''), COALESCE(f.type,''), COALESCE(f.size,0)
        FROM (
            SELECT id, author_id, text, created_at, file_id, `+source+`
            AND id>$2 AND ($3::bigint=0 OR id<$3)
            ORDER BY CASE WHEN $2>0 THEN id ELSE -id END LIMIT $4
        ) m LEFT JOIN files.files f ON f.id=m.file_id ORDER BY m.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Message{}
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, m.Target(kind), &m.AuthorID, &m.Text, &m.CreatedAt, &m.FileName, &m.FileType, &m.FileSize); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *ChatRepo) FileID(kind models.Kind, profileID, id, messageID int64) (int64, error) {
	var row *sql.Row
	switch kind {
	case models.Company:
		row = r.db.QueryRow("SELECT file_id FROM company_messages WHERE company_id=$1 AND id=$2 AND file_id IS NOT NULL", id, messageID)
	case models.CompanyTask:
		row = r.db.QueryRow("SELECT file_id FROM company_task_messages WHERE task_id=$1 AND id=$2 AND file_id IS NOT NULL", id, messageID)
	case models.Direct:
		row = r.db.QueryRow("SELECT file_id FROM direct_messages WHERE "+dialog("$2")+" AND id=$3 AND file_id IS NOT NULL", id, profileID, messageID)
	default:
		return 0, sql.ErrNoRows
	}
	var fileID int64
	err := row.Scan(&fileID)
	return fileID, err
}
