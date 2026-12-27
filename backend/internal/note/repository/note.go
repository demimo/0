package repository

import (
	"database/sql"

	"backend/internal/note/models"
)

type NoteRepo struct {
	db *sql.DB
}

func NewNoteRepo(db *sql.DB) *NoteRepo {
	return &NoteRepo{db: db}
}

func scanNote(row *sql.Row) (*models.Note, error) {
	var n models.Note
	err := row.Scan(&n.ID, &n.FolderID, &n.Title, &n.Content, &n.UpdatedAt)
	if err != nil {
		return nil, mapFolderError(err)
	}
	return &n, nil
}

func (r *NoteRepo) Create(profileID int64, content string, folderID *int64) (*models.Note, error) {
	// Счётчик общий для всех сессий профиля. Удаление заметок не меняет нумерацию.
	return scanNote(r.db.QueryRow(
		`WITH next_number AS (
            INSERT INTO counters (profile_id, last_number) VALUES ($1, 1)
            ON CONFLICT (profile_id) DO UPDATE SET last_number = counters.last_number + 1
            RETURNING profile_id, last_number
        )
        INSERT INTO notes (profile_id, title, content, folder_id)
        SELECT profile_id, 'Untitled-' || last_number, $2, $3 FROM next_number
        RETURNING id, folder_id, title, content, updated_at`, profileID, content, folderID,
	))
}

func (r *NoteRepo) List(profileID, beforeID int64, limit int, folderID *int64) ([]models.Summary, error) {
	query := `SELECT id, folder_id, title, left(content, 100), updated_at FROM notes
         WHERE profile_id = $1 AND ($2::bigint = 0 OR id < $2)`
	args := []any{profileID, beforeID, limit}
	// Без фильтра сохраняем прежний плоский список. Ноль — только корень.
	if folderID != nil {
		if *folderID == 0 {
			query += " AND folder_id IS NULL"
		} else {
			query += " AND folder_id = $4"
			args = append(args, *folderID)
		}
	}
	rows, err := r.db.Query(query+" ORDER BY id DESC LIMIT $3", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Summary{}
	for rows.Next() {
		var n models.Summary
		if err := rows.Scan(&n.ID, &n.FolderID, &n.Title, &n.Preview, &n.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *NoteRepo) Get(profileID, id int64) (*models.Note, error) {
	return scanNote(r.db.QueryRow(
		`SELECT id, folder_id, title, content, updated_at FROM notes WHERE profile_id = $1 AND id = $2`,
		profileID, id,
	))
}

func (r *NoteRepo) Update(profileID, id int64, title, content *string) (*models.Note, error) {
	return scanNote(r.db.QueryRow(
		`UPDATE notes SET title = COALESCE($3, title), content = COALESCE($4, content), updated_at = now()
         WHERE profile_id = $1 AND id = $2 RETURNING id, folder_id, title, content, updated_at`,
		profileID, id, title, content,
	))
}

func (r *NoteRepo) Delete(profileID, id int64) error {
	return r.db.QueryRow(`DELETE FROM notes WHERE profile_id = $1 AND id = $2 RETURNING id`, profileID, id).Scan(&id)
}
