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

func (r *PersonalTaskRepo) Create(t *models.Task) error {

	return r.db.QueryRow(
		`INSERT INTO personal_tasks (author_id, title, description)
		 VALUES ($1, $2, $3)
		 RETURNING id, status, created_at`,
		t.AuthorID, t.Title, t.Description,
	).Scan(&t.ID, &t.Status, &t.CreatedAt)
}

func (r *PersonalTaskRepo) GetByID(id int64) (*models.Task, error) {

	var t models.Task
	err := r.db.QueryRow(
		`SELECT id, author_id, title, description, status, created_at
		 FROM personal_tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.AuthorID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *PersonalTaskRepo) ListByAuthor(authorID, beforeID int64, limit int) ([]*models.Task, error) {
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

	list := []*models.Task{}
	for rows.Next() {
		var t models.Task
		err := rows.Scan(&t.ID, &t.AuthorID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}

	return list, rows.Err()
}

func (r *PersonalTaskRepo) Update(t *models.Task) error {

	_, err := r.db.Exec(
		`UPDATE personal_tasks SET title = $1, description = $2, status = $3 WHERE id = $4`,
		t.Title, t.Description, t.Status, t.ID,
	)
	return err
}

func (r *PersonalTaskRepo) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM personal_tasks WHERE id=$1", id)
	return err
}

func (r *PersonalTaskRepo) DeleteByAuthor(tx *sql.Tx, profileID int64) error {
	_, err := tx.Exec("DELETE FROM tasks.personal_tasks WHERE author_id=$1", profileID)
	return err
}

func (r *PersonalTaskRepo) DeleteOrphans() error {
	_, err := r.db.Exec(`DELETE FROM personal_tasks t
		WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id=t.author_id)`)
	return err
}
