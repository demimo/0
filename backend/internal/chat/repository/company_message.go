package repository

import (
	"database/sql"

	"backend/internal/chat/models"
	"backend/internal/platform"
)

type CompanyMessageRepo struct {
	db *sql.DB
}

func NewCompanyMessageRepo(db *sql.DB) *CompanyMessageRepo {
	return &CompanyMessageRepo{db: db}
}

func (r *CompanyMessageRepo) Create(tx *sql.Tx, m *models.CompanyMessage) error {

	var db platform.RowQuerier = r.db
	if tx != nil {
		db = tx
	}
	return db.QueryRow(
		`INSERT INTO chats.company_messages (company_id, author_id, text, file_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		m.CompanyID, m.AuthorID, m.Text, m.FileID,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *CompanyMessageRepo) GetByID(id int64) (*models.CompanyMessage, error) {

	var m models.CompanyMessage
	err := r.db.QueryRow(
		`SELECT id, company_id, author_id, text, file_id, created_at
		 FROM company_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.CompanyID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *CompanyMessageRepo) List(companyID, afterID, beforeID int64, limit int) ([]*models.CompanyMessage, error) {

	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, company_id, author_id, text, file_id, created_at
		   FROM company_messages
		   WHERE company_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $4
		 ) m ORDER BY id`, companyID, afterID, beforeID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.CompanyMessage{}
	for rows.Next() {
		var m models.CompanyMessage
		err := rows.Scan(&m.ID, &m.CompanyID, &m.AuthorID, &m.Text, &m.FileID, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
