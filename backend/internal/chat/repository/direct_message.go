package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type DirectMessageRepo struct {
	db *sql.DB
}

func NewDirectMessageRepo(db *sql.DB) *DirectMessageRepo {
	return &DirectMessageRepo{db: db}
}

func (r *DirectMessageRepo) Create(m *models.DirectMessage) error {
	// вставляем сообщение, получаем id и время отправки
	return r.db.QueryRow(
		`INSERT INTO direct_messages (author_id, recipient_id, text, file_id, file_name, file_type, file_size)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		m.AuthorID, m.RecipientID, m.Text, m.FileID, m.FileName, m.FileType, m.FileSize,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *DirectMessageRepo) GetByID(id int64) (*models.DirectMessage, error) {
	// ищем сообщение по id и раскладываем колонки по полям
	var m models.DirectMessage
	err := r.db.QueryRow(
		`SELECT id, author_id, recipient_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM direct_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// Сообщения переписки профилей a и b по порядку отправки, не больше limit:
//   - afterID > 0 — первые после afterID (новые);
//   - иначе — последние до beforeID (0 — самые последние);
//   - q не пустой — только сообщения с этим текстом.
func (r *DirectMessageRepo) List(a, b, afterID, beforeID int64, q string, limit int) ([]*models.DirectMessage, error) {
	// с afterID берём первые limit после него, иначе — последние limit;
	// снаружи переворачиваем по порядку отправки
	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, author_id, recipient_id, text, file_id, file_name, file_type, file_size, created_at
		   FROM direct_messages
		   WHERE ((author_id = $1 AND recipient_id = $2) OR (author_id = $2 AND recipient_id = $1))
		     AND id > $3 AND ($4::bigint = 0 OR id < $4) AND ($5 = '' OR text ILIKE $5)
		   ORDER BY CASE WHEN $3 > 0 THEN id ELSE -id END LIMIT $6
		 ) m ORDER BY id`, a, b, afterID, beforeID, containsPattern(q), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.DirectMessage{}
	for rows.Next() {
		var m models.DirectMessage
		err := rows.Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

// Последнее сообщение каждой личной переписки профиля — по одному на собеседника.
// Нужно списку «Сообщения».
func (r *DirectMessageRepo) ListLast(profileID int64) ([]*models.DirectMessage, error) {
	// собеседник — тот из двоих, кто не profileID;
	// DISTINCT ON оставляет по одной строке на собеседника — самую новую
	rows, err := r.db.Query(
		`SELECT DISTINCT ON (partner_id) id, author_id, recipient_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM (
		   SELECT *, CASE WHEN author_id = $1 THEN recipient_id ELSE author_id END AS partner_id
		   FROM direct_messages
		   WHERE author_id = $1 OR recipient_id = $1
		 ) m
		 ORDER BY partner_id, id DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.DirectMessage{}
	for rows.Next() {
		var m models.DirectMessage
		err := rows.Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
