package repository

import (
	"database/sql"
	"fmt"
	"io"
	"slices"
	"strings"

	filemodels "backend/internal/file/models"
	"backend/internal/note/models"
	"backend/internal/platform/random"
)

type ObjectStorage interface {
	PutAt(key string, reader io.Reader, size int64, contentType string) error
	Copy(from, to string) error
	Get(key string) (io.ReadCloser, error)
	Delete(key string) error
}

type driveTx struct {
	*sql.Tx
	repo      *NoteRepo
	profile   int64
	dirs      map[int64]models.Folder
	migrating bool
}

func (r *NoteRepo) change(profileID int64, apply func(*driveTx) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockProfile(tx, profileID); err != nil {
		return err
	}
	drive := &driveTx{Tx: tx, repo: r, profile: profileID}
	if err := apply(drive); err != nil {
		return mapFolderError(err)
	}
	return tx.Commit()
}

// Имена остаются читаемыми, а id разделяют одноимённые файлы и папки в корзине.
// Ограничиваем длину компонента также для S3 поверх файловой системы.
func component(name string) string {
	name = models.Filename(name, false)
	if len(name) <= 210 {
		return name
	}
	return strings.ToValidUTF8(name[:148], "") + "…" + strings.ToValidUTF8(name[len(name)-58:], "")
}

func (tx *driveTx) key(parent *int64, deleted bool, suffix string) (string, error) {
	if parent != nil && tx.dirs == nil {
		if err := tx.loadFolders(parent); err != nil {
			return "", err
		}
	}
	var parts []string
	for parent != nil {
		f, ok := tx.dirs[*parent]
		if !ok {
			return "", sql.ErrNoRows
		}
		parts = append(parts, fmt.Sprintf("%d-%s/", f.ID, component(f.Name)))
		parent = f.ParentID
	}
	slices.Reverse(parts)
	section := "files"
	if deleted {
		section = "trash"
	}
	prefix := fmt.Sprintf("drive/%d/%s/", tx.profile, section)
	// Старые деревья могли иметь произвольную глубину. Оставляем запас
	// под имя файла, чтобы маркер и файлы оказались в одном префиксе.
	// У ближайшего оставшегося предка по-прежнему уникальный id.
	dirs := strings.Join(parts, "")
	if len(prefix)+len(dirs)+255 > 1024 {
		prefix += "_deep/"
		for len(prefix)+len(dirs)+255 > 1024 {
			_, dirs, _ = strings.Cut(dirs, "/")
		}
	}
	path := prefix + dirs + suffix
	// Регистрируем объект отдельным запросом до PUT. Удаление заявки
	// фиксируется в одной транзакции с метаданными файла. При откате
	// или аварийном завершении заявка остаётся для фоновой очистки.
	if _, err := tx.repo.db.Exec("INSERT INTO retired_objects(key) VALUES ($1)", path); err != nil {
		return "", err
	}
	var reserved string
	err := tx.QueryRow("DELETE FROM retired_objects WHERE key=$1 RETURNING key", path).Scan(&reserved)
	return reserved, err
}

// При автосохранении нужны только предки одной заметки, при переносе
// дерева справочник загружается один раз для всех его элементов.
func (tx *driveTx) loadFolders(parent *int64) error {
	rows, err := tx.Query(`WITH RECURSIVE dirs AS (
        SELECT id, parent_id, name FROM folders WHERE profile_id=$1 AND ($2::bigint IS NULL OR id=$2)
        UNION ALL
        SELECT f.id, f.parent_id, f.name FROM folders f JOIN dirs d ON f.id=d.parent_id
        WHERE $2 IS NOT NULL AND f.profile_id=$1
    ) SELECT * FROM dirs`, tx.profile, parent)
	if err != nil {
		return err
	}
	defer rows.Close()
	tx.dirs = make(map[int64]models.Folder)
	for rows.Next() {
		var f models.Folder
		if err := rows.Scan(&f.ID, &f.ParentID, &f.Name); err != nil {
			return err
		}
		tx.dirs[f.ID] = f
	}
	return rows.Err()
}

func (tx *driveTx) write(n *object, upload *filemodels.Upload, clone bool) error {
	var delta int64
	if upload != nil {
		delta = upload.Size
		if n.FileSize != nil {
			delta -= *n.FileSize
		}
		n.FileType, n.FileSize = &upload.Type, &upload.Size
	}
	if !tx.migrating {
		if err := tx.repo.files.CheckSpace(tx.Tx, tx.profile, delta); err != nil {
			return err
		}
	}
	token, err := random.Token(8)
	if err != nil {
		return err
	}
	n.Filename = models.Filename(n.Title, n.Editable)
	key, err := tx.key(n.FolderID, n.deleted, fmt.Sprintf("%d-%s-%s", n.ID, token, component(n.Filename)))
	if err != nil {
		return err
	}
	if upload != nil {
		err = tx.repo.storage.PutAt(key, upload.Reader, upload.Size, upload.Type)
	} else {
		err = tx.repo.storage.Copy(n.key, key)
	}
	if err != nil {
		return err
	}

	if n.FileID != nil && !clone {
		if _, err := tx.Exec(`UPDATE files.files SET key=$2, name=$3, size=$4 WHERE id=$1`,
			n.FileID, key, n.Filename, n.FileSize); err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO retired_objects(key) VALUES ($1)", n.key)
		return err
	}
	// На этапе SQL-копирования file_id указывает на источник. У каждой
	// новой записи будет собственный объект, в том числе у вложенных копий.
	var id int64
	err = tx.QueryRow(`INSERT INTO files.files (author_id, key, name, type, size, copy_of)
        VALUES ($1,$2,$3,$4,$5, CASE WHEN $6 THEN NULL ELSE
            (SELECT COALESCE(copy_of,id) FROM files.files WHERE id=$7) END)
        RETURNING id`, tx.profile, key, n.Filename, n.FileType, n.FileSize, n.Editable, n.FileID).Scan(&id)
	if err != nil {
		return err
	}
	n.FileID = &id
	_, err = tx.Exec("UPDATE notes SET file_id=$2, content='' WHERE id=$1", n.ID, id)
	return err
}

// sync переносит только затронутые ветви, включая пустые каталоги. Для
// обычного переноса содержимое копируется на стороне S3.
func (tx *driveTx) sync(roots models.Selection, clone bool) error {
	if err := tx.loadFolders(nil); err != nil {
		return err
	}
	rows, err := tx.Query(subtree+`
        SELECT id, deleted_at IS NOT NULL FROM folders
        WHERE profile_id=$1 AND (id IN (SELECT id FROM tree) OR ($3 AND marker IS NULL))`,
		tx.profile, roots.FolderIDs, tx.migrating)
	if err != nil {
		return err
	}
	defer rows.Close()
	dirs := make(map[int64]bool)
	for rows.Next() {
		var id int64
		var deleted bool
		if err := rows.Scan(&id, &deleted); err != nil {
			return err
		}
		dirs[id] = deleted
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, deleted := range dirs {
		token, err := random.Token(8)
		if err != nil {
			return err
		}
		key, err := tx.key(&id, deleted, ".folder-"+token)
		if err != nil {
			return err
		}
		if err := tx.repo.storage.PutAt(key, strings.NewReader(""), 0, "application/x-directory"); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE folders SET marker=$2 WHERE id=$1", id, key); err != nil {
			return err
		}
	}

	rows, err = tx.Query(subtree+" "+objects+` AND (n.id=ANY($3) OR n.folder_id IN (SELECT id FROM tree)
        OR ($4 AND (n.file_id IS NULL OR f.key NOT LIKE 'drive/%')))`,
		tx.profile, roots.FolderIDs, roots.NoteIDs, tx.migrating)
	if err != nil {
		return err
	}
	defer rows.Close()
	var items []object
	for rows.Next() {
		var n object
		if err := n.scan(rows); err != nil {
			return err
		}
		items = append(items, n)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if clone {
		var delta int64
		for _, n := range items {
			if n.Editable {
				delta += *n.FileSize
			}
		}
		if err := tx.repo.files.CheckSpace(tx.Tx, tx.profile, delta); err != nil {
			return err
		}
	}
	seen := make(map[int64]bool)
	for i := range items {
		n := &items[i]
		var upload *filemodels.Upload
		duplicate := clone
		if tx.migrating {
			if n.FileID == nil {
				var text string
				if err := tx.QueryRow("SELECT content FROM notes WHERE id=$1", n.ID).Scan(&text); err != nil {
					return err
				}
				upload = textUpload(text)
			} else {
				duplicate = seen[*n.FileID]
				seen[*n.FileID] = true
			}
		}
		if err := tx.write(n, upload, duplicate); err != nil {
			return err
		}
	}
	return nil
}

// Перенос возобновляется с первого незавершённого профиля после перезапуска.
// Старые данные переносим и при превышении квоты, не блокируя их чтение.
func (r *NoteRepo) MigrateObjects() error {
	rows, err := r.db.Query(`SELECT profile_id FROM folders WHERE marker IS NULL
        UNION SELECT n.profile_id FROM notes n LEFT JOIN files.files f ON f.id=n.file_id
        WHERE n.file_id IS NULL OR f.key NOT LIKE 'drive/%'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var profiles []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		profiles = append(profiles, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range profiles {
		if err := r.change(id, func(tx *driveTx) error {
			tx.migrating = true
			return tx.sync(models.Selection{}, false)
		}); err != nil {
			return fmt.Errorf("профиль %d: %w", id, err)
		}
	}
	return nil
}
