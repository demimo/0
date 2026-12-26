package repository

import (
	"database/sql"

	"backend/internal/platform"
	"backend/internal/user/models"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Create(s *models.Session) error {
	return insertSession(r.db, s)
}

func insertSession(db platform.RowQuerier, s *models.Session) error {
	// вставляем сессию, получаем id и дату создания
	return db.QueryRow(
		`INSERT INTO sessions (token, account_id, profile_id, user_agent, ip, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		s.Token, s.AccountID, s.ProfileID, s.UserAgent, s.IP, s.ExpiresAt,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *SessionRepo) GetByID(id int64) (*models.Session, error) {
	// ищем сессию по id и раскладываем колонки по полям
	var s models.Session
	err := r.db.QueryRow(
		`SELECT id, token, account_id, profile_id, user_agent, ip, created_at, expires_at
		 FROM sessions WHERE id = $1`, id,
	).Scan(&s.ID, &s.Token, &s.AccountID, &s.ProfileID, &s.UserAgent, &s.IP, &s.CreatedAt, &s.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *SessionRepo) GetByToken(token string) (*models.Session, error) {
	// ищем сессию по токену и раскладываем колонки по полям
	var s models.Session
	err := r.db.QueryRow(
		`SELECT id, token, account_id, profile_id, user_agent, ip, created_at, expires_at
		 FROM sessions WHERE token = $1`, token,
	).Scan(&s.ID, &s.Token, &s.AccountID, &s.ProfileID, &s.UserAgent, &s.IP, &s.CreatedAt, &s.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *SessionRepo) ListByAccount(accountID int64) ([]*models.Session, error) {
	// выбираем сессии аккаунта, новые первыми
	rows, err := r.db.Query(
		`SELECT id, token, account_id, profile_id, user_agent, ip, created_at, expires_at
		 FROM sessions WHERE account_id = $1 ORDER BY created_at DESC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сессию и добавляем в список
	var list []*models.Session
	for rows.Next() {
		var s models.Session
		err := rows.Scan(&s.ID, &s.Token, &s.AccountID, &s.ProfileID, &s.UserAgent, &s.IP, &s.CreatedAt, &s.ExpiresAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &s)
	}

	return list, rows.Err()
}

func (r *SessionRepo) Delete(id int64) error {
	// удаляем сессию по id
	_, err := r.db.Exec(`DELETE FROM sessions WHERE id = $1`, id)
	return err
}

func (r *SessionRepo) DeleteByToken(token string) error {
	// удаляем сессию по токену
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token = $1`, token)
	return err
}
