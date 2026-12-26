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
		`SELECT COALESCE(SUM(size), 0) FROM files WHERE author_id = $1`, authorID,
	).Scan(&used)
	return used, err
}

// Create блокирует загрузки одного профиля до конца транзакции.
// Сервис получает актуальный расход места и возвращает ключ загруженного файла.
func (r *FileRepo) Create(file *models.File, store func(used int64) (string, error)) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock($1)`, file.AuthorID); err != nil {
		return err
	}
	used, err := usage(tx, file.AuthorID)
	if err != nil {
		return err
	}

	key, err := store(used)
	if err != nil {
		return err
	}
	file.Key = key

	// Отсчёт времени на привязку начинается после загрузки, даже если она была долгой.
	err = tx.QueryRow(
		`INSERT INTO files (key, name, type, size, author_id, created_at)
		 VALUES ($1, $2, $3, $4, $5, clock_timestamp())
		 RETURNING id, created_at`,
		file.Key, file.Name, file.Type, file.Size, file.AuthorID,
	).Scan(&file.ID, &file.CreatedAt)
	if err != nil {
		return err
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

// ListByIDs получает метаданные одним запросом. Удалённых файлов в результате нет.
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
