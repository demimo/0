package repository

import (
	"database/sql"

	"backend/internal/chat/models"
	"backend/internal/platform"
)

type CompanyTaskMessageRepo struct {
	db *sql.DB
}

func NewCompanyTaskMessageRepo(db *sql.DB) *CompanyTaskMessageRepo {
	return &CompanyTaskMessageRepo{db: db}
}

func (r *CompanyTaskMessageRepo) Create(tx *sql.Tx, m *models.CompanyTaskMessage) error {

	var db platform.RowQuerier = r.db
	if tx != nil {
		db = tx
	}
	return db.QueryRow(
		`INSERT INTO chats.company_task_messages (task_id, author_id, text, file_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		m.TaskID, m.AuthorID, m.Text, m.FileID,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *CompanyTaskMessageRepo) GetByID(id int64) (*models.CompanyTaskMessage, error) {

	var m models.CompanyTaskMessage
	err := r.db.QueryRow(
		`SELECT id, task_id, author_id, text, file_id, created_at
		 FROM company_task_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *CompanyTaskMessageRepo) List(taskID, afterID, beforeID int64, limit int) ([]*models.CompanyTaskMessage, error) {

	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, task_id, author_id, text, file_id, created_at
		   FROM company_task_messages
		   WHERE task_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $4
		 ) m ORDER BY id`, taskID, afterID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.CompanyTaskMessage{}
	for rows.Next() {
		var m models.CompanyTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

func (r *CompanyTaskMessageRepo) ListLast(taskIDs []int64, authorID int64) ([]*models.CompanyTaskMessage, error) {

	rows, err := r.db.Query(
		`SELECT DISTINCT ON (task_id) id, task_id, author_id, text, file_id, created_at
		 FROM company_task_messages
		 WHERE task_id = ANY($1)
		    OR task_id IN (SELECT task_id FROM company_task_messages WHERE author_id = $2)
		 ORDER BY task_id, id DESC`, taskIDs, authorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.CompanyTaskMessage{}
	for rows.Next() {
		var m models.CompanyTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
