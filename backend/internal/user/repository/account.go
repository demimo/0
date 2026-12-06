package repository

import (
	"database/sql"

	"backend/internal/user/models"
)

type AccountRepo struct {
	db *sql.DB
}

func NewAccountRepo(db *sql.DB) *AccountRepo {
	return &AccountRepo{db: db}
}

func (r *AccountRepo) Create(a *models.Account) error {
	// вставляем аккаунт, получаем id и дату создания
	return mapErr(r.db.QueryRow(
		`INSERT INTO accounts (login, password_hash, secret_code)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		a.Login, a.PasswordHash, a.SecretCode,
	).Scan(&a.ID, &a.CreatedAt))
}

func (r *AccountRepo) GetByID(id int64) (*models.Account, error) {
	// ищем аккаунт по id и раскладываем колонки по полям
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
	// ищем аккаунт по логину и раскладываем колонки по полям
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
	// ищем аккаунт по секретному коду и раскладываем колонки по полям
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
	// обновляем все изменяемые поля
	_, err := r.db.Exec(
		`UPDATE accounts SET login = $1, password_hash = $2, secret_code = $3 WHERE id = $4`,
		a.Login, a.PasswordHash, a.SecretCode, a.ID,
	)
	return mapErr(err)
}

func (r *AccountRepo) Delete(id int64) error {
	// удаляем аккаунт по id
	_, err := r.db.Exec(`DELETE FROM accounts WHERE id = $1`, id)
	return err
}
