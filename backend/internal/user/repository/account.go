package repository

import (
	"database/sql"

	"backend/internal/platform"
	"backend/internal/user/models"
)

type AccountRepo struct {
	db *sql.DB
}

func NewAccountRepo(db *sql.DB) *AccountRepo {
	return &AccountRepo{db: db}
}

func (r *AccountRepo) Register(a *models.Account, p *models.Profile, s *models.Session) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRow(
		`INSERT INTO accounts (login, password_hash, secret_code)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		a.Login, a.PasswordHash, a.SecretCode,
	).Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return mapErr(err)
	}

	p.AccountID = a.ID
	if err := insertProfile(tx, p); err != nil {
		return err
	}
	s.AccountID, s.ProfileID = a.ID, p.ID
	if err := insertSession(tx, s); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *AccountRepo) GetByID(id int64) (*models.Account, error) {

	var a models.Account
	err := r.db.QueryRow(
		`SELECT id, login, password_hash, secret_code, created_at
		 FROM accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.Login, &a.PasswordHash, &a.SecretCode, &a.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *AccountRepo) GetByLogin(login string) (*models.Account, error) {

	var a models.Account
	err := r.db.QueryRow(
		`SELECT id, login, password_hash, secret_code, created_at
		 FROM accounts WHERE login = $1`, login,
	).Scan(&a.ID, &a.Login, &a.PasswordHash, &a.SecretCode, &a.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *AccountRepo) GetBySecretCode(code string) (*models.Account, error) {

	var a models.Account
	err := r.db.QueryRow(
		`SELECT id, login, password_hash, secret_code, created_at
		 FROM accounts WHERE secret_code = $1`, code,
	).Scan(&a.ID, &a.Login, &a.PasswordHash, &a.SecretCode, &a.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *AccountRepo) Update(a *models.Account) error {

	_, err := r.db.Exec(
		`UPDATE accounts SET login = $1, password_hash = $2, secret_code = $3 WHERE id = $4`,
		a.Login, a.PasswordHash, a.SecretCode, a.ID,
	)
	return mapErr(err)
}

func (r *AccountRepo) Delete(id int64, onDelete func(*sql.Tx, int64, *int64) error) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		var profileID int64
		var avatarID *int64
		err := tx.QueryRow(`DELETE FROM accounts a USING profiles p
			WHERE a.id=$1 AND p.account_id=a.id RETURNING p.id, p.avatar_file_id`, id).Scan(&profileID, &avatarID)
		if err != nil {
			return err
		}
		return onDelete(tx, profileID, avatarID)
	})
}
