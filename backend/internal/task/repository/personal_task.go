package repository

import (
	"database/sql"

	"backend/internal/task/models"
)

type PersonalTaskRepo struct {
	db *sql.DB
}

func NewPersonalTaskRepo(db *sql.DB) *PersonalTaskRepo {
	return &PersonalTaskRepo{db: db}
}

func (r *PersonalTaskRepo) Create(t *models.PersonalTask) error {

	return r.db.QueryRow(
		`INSERT INTO personal_tasks (author_id, title, description)
		 VALUES ($1, $2, $3)
		 RETURNING id, status, created_at`,
		t.AuthorID, t.Title, t.Description,
	).Scan(&t.ID, &t.Status, &t.CreatedAt)
}

func (r *PersonalTaskRepo) GetByID(id int64) (*models.PersonalTask, error) {

	var t models.PersonalTask
	err := r.db.QueryRow(
		`SELECT id, author_id, title, description, status, created_at
		 FROM personal_tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.AuthorID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *PersonalTaskRepo) ListByAuthor(authorID, beforeID int64, limit int) ([]*models.PersonalTask, error) {
	rows, err := r.db.Query(
		`SELECT id, author_id, title, description, status, created_at
		 FROM personal_tasks
		 WHERE author_id = $1 AND ($2::bigint = 0 OR id < $2)
		 ORDER BY id DESC LIMIT $3`, authorID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.PersonalTask{}
	for rows.Next() {
		var t models.PersonalTask
		err := rows.Scan(&t.ID, &t.AuthorID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}

	return list, rows.Err()
}

func (r *PersonalTaskRepo) ListByIDs(authorID int64, ids []int64) ([]*models.PersonalTask, error) {
	rows, err := r.db.Query(
		`SELECT id, author_id, title, description, status, created_at
		 FROM personal_tasks WHERE author_id = $1 AND id = ANY($2)`, authorID, ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.PersonalTask{}
	for rows.Next() {
		var t models.PersonalTask
		err := rows.Scan(&t.ID, &t.AuthorID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}

	return list, rows.Err()
}

func (r *PersonalTaskRepo) Update(t *models.PersonalTask) error {

	_, err := r.db.Exec(
		`UPDATE personal_tasks SET title = $1, description = $2, status = $3 WHERE id = $4`,
		t.Title, t.Description, t.Status, t.ID,
	)
	return err
}

func (r *PersonalTaskRepo) Delete(id int64) error {

	_, err := r.db.Exec(`DELETE FROM personal_tasks WHERE id = $1`, id)
	return err
}
