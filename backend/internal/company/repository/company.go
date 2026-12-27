package repository

import (
	"database/sql"
	"time"

	"backend/internal/platform"

	"backend/internal/company/models"
)

type CompanyRepo struct {
	db *sql.DB
}

func NewCompanyRepo(db *sql.DB) *CompanyRepo {
	return &CompanyRepo{db: db}
}

func (r *CompanyRepo) CreateWithOwner(c *models.Company, profileID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRow(
		`INSERT INTO companies (name, join_code)
		 VALUES ($1, $2)
		 RETURNING id, created_at`,
		c.Name, c.JoinCode,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return err
	}

	owner := &models.Member{CompanyID: c.ID, ProfileID: profileID, Role: "owner"}
	if err := insertMember(tx, owner); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *CompanyRepo) GetByID(id int64) (*models.Company, error) {

	var c models.Company
	err := r.db.QueryRow(
		`SELECT id, name, join_code, created_at
		 FROM companies WHERE id = $1`, id,
	).Scan(&c.ID, &c.Name, &c.JoinCode, &c.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *CompanyRepo) GetByJoinCode(code string) (*models.Company, error) {

	var c models.Company
	err := r.db.QueryRow(
		`SELECT id, name, join_code, created_at
		 FROM companies WHERE join_code = $1`, code,
	).Scan(&c.ID, &c.Name, &c.JoinCode, &c.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *CompanyRepo) ListByMember(profileID int64) ([]*models.Company, error) {
	rows, err := r.db.Query(
		`SELECT c.id, c.name,
		        CASE WHEN m.role IN ('owner', 'admin') THEN c.join_code ELSE '' END,
		        c.created_at
		 FROM companies c
		 JOIN members m ON m.company_id = c.id
		 WHERE m.profile_id = $1
		 ORDER BY m.created_at`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.Company{}
	for rows.Next() {
		var c models.Company
		err := rows.Scan(&c.ID, &c.Name, &c.JoinCode, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &c)
	}

	return list, rows.Err()
}

func (r *CompanyRepo) Update(c *models.Company) error {

	_, err := r.db.Exec(
		`UPDATE companies SET name = $1, join_code = $2 WHERE id = $3`,
		c.Name, c.JoinCode, c.ID,
	)
	return err
}

func (r *CompanyRepo) Delete(id int64, onDelete func(*sql.Tx, []int64) error) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM companies WHERE id=$1", id); err != nil {
			return err
		}
		return onDelete(tx, []int64{id})
	})
}

func (r *CompanyRepo) DeleteByIDs(tx *sql.Tx, ids []int64) error {
	_, err := tx.Exec("DELETE FROM companies.companies WHERE id=ANY($1)", ids)
	return err
}

func (r *CompanyRepo) DeleteOrphans(before time.Time, onDelete func(*sql.Tx, []int64) error) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM members m
			WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id=m.profile_id)`); err != nil {
			return err
		}
		ids, err := platform.Collect[int64](tx, `DELETE FROM companies c WHERE c.created_at < $1
			AND NOT EXISTS (SELECT 1 FROM members m WHERE m.company_id=c.id AND m.role='owner')
			RETURNING c.id`, before)
		if err != nil {
			return err
		}
		return onDelete(tx, ids)
	})
}
