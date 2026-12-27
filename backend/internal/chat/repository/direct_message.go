package repository

import (
	"database/sql"

	"backend/internal/chat/models"
	"backend/internal/platform"
)

type DirectMessageRepo struct {
	db *sql.DB
}

func NewDirectMessageRepo(db *sql.DB) *DirectMessageRepo {
	return &DirectMessageRepo{db: db}
}

func (r *DirectMessageRepo) Create(tx *sql.Tx, m *models.DirectMessage) error {

	var db platform.RowQuerier = r.db
	if tx != nil {
		db = tx
	}
	return db.QueryRow(
		`INSERT INTO chats.direct_messages (author_id, recipient_id, text, file_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		m.AuthorID, m.RecipientID, m.Text, m.FileID,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *DirectMessageRepo) GetByID(id int64) (*models.DirectMessage, error) {

	var m models.DirectMessage
	err := r.db.QueryRow(
		`SELECT id, author_id, recipient_id, text, file_id, created_at
		 FROM direct_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *DirectMessageRepo) List(a, b, afterID, beforeID int64, limit int) ([]*models.DirectMessage, error) {

	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, author_id, recipient_id, text, file_id, created_at
		   FROM direct_messages
		   WHERE ((author_id = $1 AND recipient_id = $2) OR (author_id = $2 AND recipient_id = $1))
		     AND id > $3 AND ($4::bigint = 0 OR id < $4)
		   ORDER BY CASE WHEN $3 > 0 THEN id ELSE -id END LIMIT $5
		 ) m ORDER BY id`, a, b, afterID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.DirectMessage{}
	for rows.Next() {
		var m models.DirectMessage
		err := rows.Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

func (r *DirectMessageRepo) ListLast(profileID int64) ([]*models.DirectMessage, error) {

	rows, err := r.db.Query(
		`SELECT DISTINCT ON (partner_id) id, author_id, recipient_id, text, file_id, created_at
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

	list := []*models.DirectMessage{}
	for rows.Next() {
		var m models.DirectMessage
		err := rows.Scan(&m.ID, &m.AuthorID, &m.RecipientID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
