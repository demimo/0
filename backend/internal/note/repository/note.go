package repository

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	filemodels "backend/internal/file/models"
	fileservice "backend/internal/file/service"
	"backend/internal/note/models"
	"backend/internal/platform"
)

type NoteRepo struct {
	db      *sql.DB
	storage ObjectStorage
	files   *fileservice.FileService
}

func NewNoteRepo(db *sql.DB, storage ObjectStorage, files *fileservice.FileService) *NoteRepo {
	return &NoteRepo{db: db, storage: storage, files: files}
}

// Все изменения структуры профиля сериализованы, включая создание внутри
// папки, которую в другой сессии могут переместить в корзину.
func lockProfile(tx *sql.Tx, profileID int64) error {
	_, err := tx.Exec(`INSERT INTO notes.counters (profile_id, last_number) VALUES ($1, 0)
		ON CONFLICT DO NOTHING`, profileID)
	if err != nil {
		return err
	}
	return tx.QueryRow(`SELECT profile_id FROM notes.counters WHERE profile_id = $1 FOR UPDATE`, profileID).Scan(&profileID)
}

func checkFolder(tx *sql.Tx, profileID int64, id *int64) error {
	if id == nil {
		return nil
	}
	var found int64
	return tx.QueryRow(`SELECT id FROM notes.folders WHERE profile_id = $1 AND id = $2 AND deleted_at IS NULL`, profileID, id).Scan(&found)
}

func (tx *driveTx) claim(input models.Upload, editable bool) (*filemodels.Upload, error) {
	if input.UploadID == "" {
		if input.Preview != nil {
			return nil, fileservice.ErrInvalidUpload
		}
		return nil, nil
	}
	u, err := tx.repo.files.ClaimUpload(tx.Tx, tx.profile, input.UploadID)
	if err != nil {
		return nil, err
	}
	if editable {
		if input.Preview == nil || u.Type != models.TextType || u.Size > 1<<20 ||
			!strings.HasSuffix(strings.ToLower(u.Name), ".txt") || strings.ContainsRune(*input.Preview, 0) ||
			utf8.RuneCountInString(*input.Preview) > 100 || int64(len(*input.Preview)) > u.Size {
			return nil, fileservice.ErrInvalidUpload
		}
	}
	return u, nil
}

func (r *NoteRepo) Create(profileID int64, folderID *int64, input models.Upload, imported bool) (*models.Note, error) {
	n := object{Note: models.Note{FolderID: folderID}}
	n.Editable = !imported || input.Preview != nil
	err := r.change(profileID, func(tx *driveTx) error {
		if err := checkFolder(tx.Tx, profileID, folderID); err != nil {
			return err
		}
		upload, err := tx.claim(input, n.Editable)
		if err != nil {
			return err
		}
		if imported {
			if upload == nil || utf8.RuneCountInString(upload.Name) > 120 {
				return fileservice.ErrInvalidUpload
			}
			n.Title = upload.Name
		} else if err := tx.QueryRow(`UPDATE counters SET last_number = last_number + 1
			WHERE profile_id = $1 RETURNING 'Untitled-' || last_number`, profileID).Scan(&n.Title); err != nil {
			return err
		}
		err = tx.QueryRow(`INSERT INTO notes (profile_id, folder_id, title, editable, content, preview)
			VALUES ($1, $2, $3, $4, '', COALESCE($5,'')) RETURNING id, updated_at`,
			profileID, folderID, n.Title, n.Editable, input.Preview).Scan(&n.ID, &n.UpdatedAt)
		if err != nil {
			return err
		}
		return tx.write(&n, upload, false)
	})
	return &n.Note, err
}

const summaries = `SELECT n.id, n.folder_id, n.title, n.preview, n.updated_at, f.type, f.size, n.editable
	FROM notes n LEFT JOIN files.files f ON f.id = n.file_id
	WHERE n.profile_id = $1 AND n.deleted_at IS NULL`

func (r *NoteRepo) List(profileID, beforeID int64, limit int, folderID *int64, search string) ([]models.Summary, error) {
	query := summaries + " AND ($2::bigint = 0 OR n.id < $2)"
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
	if search != "" {
		args = append(args, search)
		query += fmt.Sprintf(" AND strpos(lower(f.name), lower($%d)) > 0", len(args))
	}
	return readSummaries(r.db, query+" ORDER BY n.id DESC LIMIT $3", args...)
}

func readSummaries(db querier, query string, args ...any) ([]models.Summary, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Summary{}
	for rows.Next() {
		var n models.Summary
		if err := rows.Scan(&n.ID, &n.FolderID, &n.Title, &n.Preview, &n.UpdatedAt, &n.FileType, &n.FileSize, &n.Editable); err != nil {
			return nil, err
		}
		n.Filename = models.Filename(n.Title, n.Editable)
		list = append(list, n)
	}
	return list, rows.Err()
}

const objects = `SELECT n.id, n.folder_id, n.title, n.updated_at, n.file_id, n.editable,
    n.deleted_at IS NOT NULL, f.type, f.size, COALESCE(f.key, '')
    FROM notes n LEFT JOIN files.files f ON f.id = n.file_id
    WHERE n.profile_id = $1`

type object struct {
	models.Note
	deleted bool
	key     string
}

func (n *object) scan(row interface{ Scan(...any) error }) error {
	err := row.Scan(&n.ID, &n.FolderID, &n.Title, &n.UpdatedAt, &n.FileID, &n.Editable, &n.deleted, &n.FileType, &n.FileSize, &n.key)
	n.Filename = models.Filename(n.Title, n.Editable)
	return err
}

func (r *NoteRepo) lookup(db platform.RowQuerier, profileID, id int64) (*object, error) {
	var n object
	if err := n.scan(db.QueryRow(objects+" AND n.id=$2 AND n.deleted_at IS NULL", profileID, id)); err != nil {
		return nil, err
	}
	if n.FileID == nil || n.key == "" {
		return nil, fmt.Errorf("не перенесён файл заметки %d", id)
	}
	return &n, nil
}

func (r *NoteRepo) Get(profileID, id int64) (*models.Note, error) {
	n, err := r.lookup(r.db, profileID, id)
	if err != nil {
		return nil, err
	}
	if n.Editable {
		// Подписываем именно ту версию, которой соответствует updated_at.
		n.DownloadURL, err = r.storage.DownloadURL(n.key, n.Filename)
	}
	return &n.Note, err
}

func (r *NoteRepo) Download(profileID, id int64) (string, error) {
	n, err := r.lookup(r.db, profileID, id)
	if err != nil {
		return "", err
	}
	return r.storage.DownloadURL(n.key, n.Filename)
}

func (r *NoteRepo) Update(profileID, id int64, title *string, input models.Upload, expected *time.Time) (*models.Note, error) {
	var n *object
	err := r.change(profileID, func(tx *driveTx) error {
		var err error
		n, err = r.lookup(tx, profileID, id)
		if err != nil {
			return err
		}
		if expected != nil && !expected.Equal(n.UpdatedAt) {
			return platform.NewError(http.StatusConflict, "Файл изменён в другой сессии")
		}
		if input.UploadID != "" && !n.Editable {
			return platform.NewError(http.StatusBadRequest, "нельзя редактировать содержимое загруженного файла")
		}
		upload, err := tx.claim(input, n.Editable)
		if err != nil {
			return err
		}
		if title != nil {
			n.Title = *title
		}
		if err := tx.write(n, upload, false); err != nil {
			return err
		}
		return tx.QueryRow(`UPDATE notes SET title=$2, preview=COALESCE($3,preview), updated_at=clock_timestamp()
            WHERE id=$1 RETURNING updated_at`, id, n.Title, input.Preview).Scan(&n.UpdatedAt)
	})
	if err != nil {
		return nil, err
	}
	return &n.Note, nil
}
