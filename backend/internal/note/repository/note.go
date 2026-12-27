package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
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

func (r *NoteRepo) Create(profileID int64, content string, folderID *int64) (*models.Note, error) {
	return r.create(profileID, folderID, "", &content, nil)
}

func (r *NoteRepo) Upload(profileID int64, folderID *int64, upload *filemodels.Upload) (*models.Note, error) {
	// Большие файлы и данные в других кодировках остаются доступны
	// побайтно. Для редактора нужен текст, помещающийся в JSON-запрос.
	if strings.HasSuffix(strings.ToLower(upload.Name), ".txt") && upload.Size <= 1<<20 {
		data, err := io.ReadAll(upload.Reader)
		if err != nil {
			return nil, err
		}
		text := string(data)
		encoded, err := json.Marshal(text)
		if err == nil && utf8.ValidString(text) && !strings.ContainsRune(text, 0) && len(encoded) < (1<<20)-1024 {
			return r.create(profileID, folderID, upload.Name, &text, nil)
		}
		original := *upload
		original.Reader = strings.NewReader(text)
		upload = &original
	}
	return r.create(profileID, folderID, upload.Name, nil, upload)
}

func (r *NoteRepo) create(profileID int64, folderID *int64, title string, content *string, upload *filemodels.Upload) (*models.Note, error) {
	n := object{Note: models.Note{FolderID: folderID, Title: title}}
	n.Editable = content != nil
	err := r.change(profileID, func(tx *driveTx) error {
		if err := checkFolder(tx.Tx, profileID, folderID); err != nil {
			return err
		}
		if n.Title == "" {
			if err := tx.QueryRow(`UPDATE counters SET last_number = last_number + 1
                WHERE profile_id = $1 RETURNING 'Untitled-' || last_number`, profileID).Scan(&n.Title); err != nil {
				return err
			}
		}
		if n.Editable {
			n.Content = *content
			upload = textUpload(*content)
		}
		err := tx.QueryRow(`INSERT INTO notes (profile_id, folder_id, title, editable, content, preview)
            VALUES ($1, $2, $3, $4, '', left($5,100)) RETURNING id, updated_at`,
			profileID, folderID, n.Title, n.Editable, n.Content).Scan(&n.ID, &n.UpdatedAt)
		if err != nil {
			return err
		}
		return tx.write(&n, upload, false)
	})
	return &n.Note, err
}

func textUpload(text string) *filemodels.Upload {
	return &filemodels.Upload{Reader: strings.NewReader(text), Size: int64(len(text)), Type: models.TextType}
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

func (r *NoteRepo) readText(n *object) error {
	if !n.Editable {
		return nil
	}
	reader, err := r.storage.Get(n.key)
	if err != nil {
		return err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, *n.FileSize+1))
	if err != nil {
		return err
	}
	if int64(len(data)) != *n.FileSize {
		return fmt.Errorf("неверный размер текста заметки %d", n.ID)
	}
	n.Content = string(data)
	return nil
}

func (r *NoteRepo) Get(profileID, id int64) (*models.Note, error) {
	n, err := r.lookup(r.db, profileID, id)
	if err != nil {
		return nil, err
	}
	if err := r.readText(n); err != nil {
		return nil, err
	}
	return &n.Note, nil
}

func (r *NoteRepo) Download(profileID, id int64) (*models.Note, io.ReadCloser, error) {
	n, err := r.lookup(r.db, profileID, id)
	if err != nil {
		return nil, nil, err
	}
	reader, err := r.storage.Get(n.key)
	return &n.Note, reader, err
}

func (r *NoteRepo) Update(profileID, id int64, title, content *string, expected *time.Time) (*models.Note, error) {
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
		if content != nil && !n.Editable {
			return platform.NewError(http.StatusBadRequest, "нельзя редактировать содержимое загруженного файла")
		}
		var upload *filemodels.Upload
		if content != nil {
			n.Content = *content
			upload = textUpload(*content)
		} else if err := r.readText(n); err != nil {
			return err
		}
		if title != nil {
			n.Title = *title
		}
		if err := tx.write(n, upload, false); err != nil {
			return err
		}
		return tx.QueryRow(`UPDATE notes SET title=$2, preview=left($3,100), updated_at=clock_timestamp()
            WHERE id=$1 RETURNING updated_at`, id, n.Title, n.Content).Scan(&n.UpdatedAt)
	})
	if err != nil {
		return nil, err
	}
	return &n.Note, nil
}
