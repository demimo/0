package repository

import (
	"database/sql"

	"backend/internal/platform"
	"backend/internal/task/models"
)

type CompanyTaskRepo struct {
	db *sql.DB
}

func NewCompanyTaskRepo(db *sql.DB) *CompanyTaskRepo {
	return &CompanyTaskRepo{db: db}
}

func (r *CompanyTaskRepo) Create(t *models.CompanyTask) error {

	return r.db.QueryRow(
		`INSERT INTO company_tasks (company_id, author_id, responsible_id, title, description)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, status, created_at`,
		t.CompanyID, t.AuthorID, t.ResponsibleID, t.Title, t.Description,
	).Scan(&t.ID, &t.Status, &t.CreatedAt)
}

func (r *CompanyTaskRepo) GetByID(id int64) (*models.CompanyTask, error) {

	var t models.CompanyTask
	err := r.db.QueryRow(
		`SELECT id, company_id, author_id, responsible_id, title, description, status, created_at
		 FROM company_tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.CompanyID, &t.AuthorID, &t.ResponsibleID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *CompanyTaskRepo) ListByCompany(companyID, beforeID int64, limit int) ([]*models.CompanyTask, error) {
	rows, err := r.db.Query(
		`SELECT id, company_id, author_id, responsible_id, title, description, status, created_at
		 FROM company_tasks
		 WHERE company_id = $1 AND ($2::bigint = 0 OR id < $2)
		 ORDER BY id DESC LIMIT $3`, companyID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.CompanyTask{}
	for rows.Next() {
		var t models.CompanyTask
		err := rows.Scan(&t.ID, &t.CompanyID, &t.AuthorID, &t.ResponsibleID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}

	return list, rows.Err()
}

func (r *CompanyTaskRepo) ListByIDs(ids []int64) ([]*models.CompanyTask, error) {
	rows, err := r.db.Query(
		`SELECT id, company_id, author_id, responsible_id, title, description, status, created_at
		 FROM company_tasks WHERE id = ANY($1)`, ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.CompanyTask{}
	for rows.Next() {
		var t models.CompanyTask
		err := rows.Scan(&t.ID, &t.CompanyID, &t.AuthorID, &t.ResponsibleID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &t)
	}

	return list, rows.Err()
}

func (r *CompanyTaskRepo) ListIDsByPerson(profileID int64) ([]int64, error) {
	rows, err := r.db.Query(
		`SELECT id FROM company_tasks WHERE author_id = $1 OR responsible_id = $1`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, rows.Err()
}

func (r *CompanyTaskRepo) Update(t *models.CompanyTask) error {

	_, err := r.db.Exec(
		`UPDATE company_tasks SET responsible_id = $1, title = $2, description = $3, status = $4 WHERE id = $5`,
		t.ResponsibleID, t.Title, t.Description, t.Status, t.ID,
	)
	return err
}

func (r *CompanyTaskRepo) Delete(id int64, onDelete func(*sql.Tx, []int64) error) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM company_tasks WHERE id=$1", id); err != nil {
			return err
		}
		return onDelete(tx, []int64{id})
	})
}

func (r *CompanyTaskRepo) DeleteByCompany(tx *sql.Tx, companyIDs []int64) ([]int64, error) {
	return platform.Collect[int64](tx, "DELETE FROM tasks.company_tasks WHERE company_id=ANY($1) RETURNING id", companyIDs)
}

func (r *CompanyTaskRepo) DeleteOrphans(onDelete func(*sql.Tx, []int64) error) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		ids, err := platform.Collect[int64](tx, `DELETE FROM company_tasks t
			WHERE NOT EXISTS (SELECT 1 FROM companies.companies p WHERE p.id=t.company_id)
			RETURNING t.id`)
		if err != nil || len(ids) == 0 {
			return err
		}
		return onDelete(tx, ids)
	})
}
