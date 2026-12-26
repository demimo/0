package repository

import (
	"database/sql"

	"backend/internal/company/models"
)

type CompanyRepo struct {
	db *sql.DB
}

func NewCompanyRepo(db *sql.DB) *CompanyRepo {
	return &CompanyRepo{db: db}
}

// CreateWithOwner сохраняет компанию и её первого участника одной транзакцией.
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
	// ищем компанию по id и раскладываем колонки по полям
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
	// ищем компанию по коду вступления и раскладываем колонки по полям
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

// Компании, в которых состоит профиль, в порядке вступления.
// Код компании отдаётся только владельцу и админу, остальным — пустой.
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

	// читаем каждую строку в компанию и добавляем в список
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
	// обновляем все изменяемые поля
	_, err := r.db.Exec(
		`UPDATE companies SET name = $1, join_code = $2 WHERE id = $3`,
		c.Name, c.JoinCode, c.ID,
	)
	return err
}

func (r *CompanyRepo) Delete(id int64) error {
	// удаляем компанию по id, участники удалятся каскадом
	_, err := r.db.Exec(`DELETE FROM companies WHERE id = $1`, id)
	return err
}
