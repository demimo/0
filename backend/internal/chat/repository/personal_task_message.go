package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type PersonalTaskMessageRepo struct {
	db *sql.DB
}

func NewPersonalTaskMessageRepo(db *sql.DB) *PersonalTaskMessageRepo {
	return &PersonalTaskMessageRepo{db: db}
}

func (r *PersonalTaskMessageRepo) Create(m *models.PersonalTaskMessage) error {

	return r.db.QueryRow(
		`INSERT INTO personal_task_messages (task_id, author_id, text, file_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		m.TaskID, m.AuthorID, m.Text, m.FileID,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *PersonalTaskMessageRepo) GetByID(id int64) (*models.PersonalTaskMessage, error) {

	var m models.PersonalTaskMessage
	err := r.db.QueryRow(
		`SELECT id, task_id, author_id, text, file_id, created_at
		 FROM personal_task_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *PersonalTaskMessageRepo) List(taskID, afterID, beforeID int64, limit int) ([]*models.PersonalTaskMessage, error) {

	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, task_id, author_id, text, file_id, created_at
		   FROM personal_task_messages
		   WHERE task_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $4
		 ) m ORDER BY id`, taskID, afterID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.PersonalTaskMessage{}
	for rows.Next() {
		var m models.PersonalTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

func (r *PersonalTaskMessageRepo) ListLast(authorID int64) ([]*models.PersonalTaskMessage, error) {

	rows, err := r.db.Query(
		`SELECT DISTINCT ON (task_id) id, task_id, author_id, text, file_id, created_at
		 FROM personal_task_messages
		 WHERE author_id = $1
		 ORDER BY task_id, id DESC`, authorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.PersonalTaskMessage{}
	for rows.Next() {
		var m models.PersonalTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
