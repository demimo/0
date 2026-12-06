package repository

import (
	"database/sql"

	"backend/internal/company/models"
)

type MemberRepo struct {
	db *sql.DB
}

func NewMemberRepo(db *sql.DB) *MemberRepo {
	return &MemberRepo{db: db}
}

func (r *MemberRepo) Create(m *models.Member) error {
	// вставляем участника, получаем id и дату вступления
	return r.db.QueryRow(
		`INSERT INTO members (company_id, profile_id, role)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		m.CompanyID, m.ProfileID, m.Role,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *MemberRepo) GetByProfile(companyID, profileID int64) (*models.Member, error) {
	// ищем участника компании по его профилю; не в этой компании — не найдётся
	var m models.Member
	err := r.db.QueryRow(
		`SELECT id, company_id, profile_id, role, created_at
		 FROM members WHERE company_id = $1 AND profile_id = $2`, companyID, profileID,
	).Scan(&m.ID, &m.CompanyID, &m.ProfileID, &m.Role, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *MemberRepo) ListByCompany(companyID int64) ([]*models.Member, error) {
	// выбираем участников компании, первыми вступившие раньше
	rows, err := r.db.Query(
		`SELECT id, company_id, profile_id, role, created_at
		 FROM members WHERE company_id = $1 ORDER BY created_at`, companyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в участника и добавляем в список
	var list []*models.Member
	for rows.Next() {
		var m models.Member
		err := rows.Scan(&m.ID, &m.CompanyID, &m.ProfileID, &m.Role, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

func (r *MemberRepo) Update(m *models.Member) error {
	// меняется только роль
	_, err := r.db.Exec(`UPDATE members SET role = $1 WHERE id = $2`, m.Role, m.ID)
	return err
}

func (r *MemberRepo) Delete(id int64) error {
	// удаляем участника по id
	_, err := r.db.Exec(`DELETE FROM members WHERE id = $1`, id)
	return err
}
