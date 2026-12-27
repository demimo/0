package repository

import (
	"database/sql"

	"backend/internal/file/models"
	"backend/internal/platform"
)

type FileRepo struct {
	db *sql.DB
}

func NewFileRepo(db *sql.DB) *FileRepo {
	return &FileRepo{db: db}
}

func (r *FileRepo) Usage(authorID int64) (int64, error) {
	return usage(r.db, authorID)
}

func usage(db platform.RowQuerier, authorID int64) (int64, error) {
	var used int64
	err := db.QueryRow(
		`SELECT COALESCE(SUM(bytes), 0) FROM (
			SELECT MAX(size) AS bytes FROM files.files WHERE author_id = $1
			GROUP BY COALESCE(copy_of, id)
		) AS objects`, authorID,
	).Scan(&used)
	return used, err
}

func UsageForUpdate(tx *sql.Tx, authorID int64) (int64, error) {
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock($1)`, authorID); err != nil {
		return 0, err
	}
	return usage(tx, authorID)
}

func (r *FileRepo) Create(file *models.File, store func(used int64) (string, error), link func(*sql.Tx, *models.File) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	used, err := UsageForUpdate(tx, file.AuthorID)
	if err != nil {
		return err
	}

	key, err := store(used)
	if err != nil {
		return err
	}
	file.Key = key

	err = tx.QueryRow(
		`INSERT INTO files (key, name, type, size, author_id, created_at)
		 VALUES ($1, $2, $3, $4, $5, clock_timestamp())
		 RETURNING id, created_at`,
		file.Key, file.Name, file.Type, file.Size, file.AuthorID,
	).Scan(&file.ID, &file.CreatedAt)
	if err != nil {
		return err
	}
	if link != nil {
		if err := link(tx, file); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *FileRepo) GetByID(id int64) (*models.File, error) {
	var file models.File
	err := r.db.QueryRow(
		`SELECT id, key, name, type, size, author_id, created_at
		 FROM files WHERE id = $1`, id,
	).Scan(&file.ID, &file.Key, &file.Name, &file.Type, &file.Size, &file.AuthorID, &file.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

func (r *FileRepo) ListByIDs(ids []int64) (map[int64]*models.File, error) {
	files := make(map[int64]*models.File, len(ids))
	if len(ids) == 0 {
		return files, nil
	}
	rows, err := r.db.Query(
		`SELECT id, key, name, type, size, author_id, created_at
		 FROM files WHERE id = ANY($1)`, ids,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var file models.File
		err := rows.Scan(&file.ID, &file.Key, &file.Name, &file.Type, &file.Size, &file.AuthorID, &file.CreatedAt)
		if err != nil {
			return nil, err
		}
		files[file.ID] = &file
	}
	return files, rows.Err()
}

func (r *FileRepo) Delete(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.Exec(`DELETE FROM files WHERE id = ANY($1)`, ids)
	return err
}
