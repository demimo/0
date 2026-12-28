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

func (r *FileRepo) InTx(run func(*sql.Tx) error) error {
	return platform.InTx(r.db, run)
}

func (r *FileRepo) Create(tx *sql.Tx, file *models.File, copyOf *int64) error {
	return tx.QueryRow(
		`INSERT INTO files.files (key, name, type, size, author_id, copy_of, created_at)
		 VALUES ($1, $2, $3, $4, $5,
			(SELECT COALESCE(copy_of,id) FROM files.files WHERE id=$6 AND author_id=$5), clock_timestamp())
		 RETURNING id`,
		file.Key, file.Name, file.Type, file.Size, file.AuthorID, copyOf,
	).Scan(&file.ID)
}

func (r *FileRepo) Replace(tx *sql.Tx, file *models.File) error {
	result, err := tx.Exec(`UPDATE files.files SET key=$2, name=$3, size=$4, type=$5
		WHERE id=$1 AND author_id=$6`,
		file.ID, file.Key, file.Name, file.Size, file.Type, file.AuthorID)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err == nil && changed == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (r *FileRepo) DownloadInfo(id int64) (key, name string, err error) {
	err = r.db.QueryRow("SELECT key, name FROM files WHERE id = $1", id).Scan(&key, &name)
	return key, name, err
}
