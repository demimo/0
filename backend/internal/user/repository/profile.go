package repository

import (
	"database/sql"

	"backend/internal/user/models"
)

type ProfileRepo struct {
	db *sql.DB
}

func NewProfileRepo(db *sql.DB) *ProfileRepo {
	return &ProfileRepo{db: db}
}

func insertProfile(tx *sql.Tx, p *models.Profile) error {

	return tx.QueryRow(
		`INSERT INTO profiles (account_id, display_name, avatar_file_id, bio)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		p.AccountID, p.DisplayName, p.AvatarFileID, p.Bio,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *ProfileRepo) GetByID(id int64) (*models.Profile, error) {

	var p models.Profile
	err := r.db.QueryRow(
		`SELECT id, account_id, display_name, avatar_file_id, bio, created_at
		 FROM profiles WHERE id = $1`, id,
	).Scan(&p.ID, &p.AccountID, &p.DisplayName, &p.AvatarFileID, &p.Bio, &p.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *ProfileRepo) ListByIDs(ids []int64) ([]*models.Profile, error) {
	rows, err := r.db.Query(
		`SELECT id, account_id, display_name, avatar_file_id, bio, created_at
		 FROM profiles WHERE id = ANY($1)`, ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.Profile{}
	for rows.Next() {
		var p models.Profile
		err := rows.Scan(&p.ID, &p.AccountID, &p.DisplayName, &p.AvatarFileID, &p.Bio, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &p)
	}

	return list, rows.Err()
}

func (r *ProfileRepo) GetByAccountID(accountID int64) (*models.Profile, error) {

	var p models.Profile
	err := r.db.QueryRow(
		`SELECT id, account_id, display_name, avatar_file_id, bio, created_at
		 FROM profiles WHERE account_id = $1`, accountID,
	).Scan(&p.ID, &p.AccountID, &p.DisplayName, &p.AvatarFileID, &p.Bio, &p.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *ProfileRepo) Update(p *models.Profile) error {

	_, err := r.db.Exec(
		`UPDATE profiles SET display_name = $1, avatar_file_id = $2, bio = $3
		 WHERE id = $4`,
		p.DisplayName, p.AvatarFileID, p.Bio, p.ID,
	)
	return err
}
