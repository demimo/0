package repository

import (
	"database/sql"
	"errors"

	"backend/internal/company/models"
	"backend/internal/platform"
)

var ErrOwnerChanged = errors.New("владелец компании уже сменился")

type MemberRepo struct {
	db *sql.DB
}

func NewMemberRepo(db *sql.DB) *MemberRepo {
	return &MemberRepo{db: db}
}

func (r *MemberRepo) Create(m *models.Member) error {
	return insertMember(r.db, m)
}

func insertMember(db platform.RowQuerier, m *models.Member) error {
	// вставляем участника, получаем id и дату вступления
	return db.QueryRow(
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

// TransferOwnership меняет обе роли атомарно. При одновременной передаче
// второй UPDATE прежнего владельца дождётся первого и заново проверит роль.
func (r *MemberRepo) TransferOwnership(owner *models.Member, targetProfileID int64) (*models.Member, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	err = checkMemberChange(tx.Exec(
		`UPDATE members SET role = 'admin' WHERE id = $1 AND role = 'owner'`, owner.ID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOwnerChanged
	}
	if err != nil {
		return nil, err
	}

	var member models.Member
	err = tx.QueryRow(
		`UPDATE members SET role = 'owner'
		 WHERE company_id = $1 AND profile_id = $2
		 RETURNING id, company_id, profile_id, role, created_at`,
		owner.CompanyID, targetProfileID,
	).Scan(&member.ID, &member.CompanyID, &member.ProfileID, &member.Role, &member.CreatedAt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &member, nil
}

// Участник мог стать владельцем после проверки прав в сервисе.
func (r *MemberRepo) Update(m *models.Member) error {
	return checkMemberChange(r.db.Exec(
		`UPDATE members SET role = $1 WHERE id = $2 AND role <> 'owner'`, m.Role, m.ID,
	))
}

func (r *MemberRepo) Delete(id int64) error {
	return checkMemberChange(r.db.Exec(`DELETE FROM members WHERE id = $1 AND role <> 'owner'`, id))
}

func checkMemberChange(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return sql.ErrNoRows
	}
	return nil
}
