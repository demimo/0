package repository

import (
	"database/sql"
	"fmt"

	"backend/internal/note/models"
	"backend/internal/platform"
)

func (r *NoteRepo) Trash(profileID int64) ([]models.TrashEntry, error) {
	rows, err := r.db.Query(`
		SELECT d.id, d.name, true AS folder, p.name, NULL, d.deleted_at, false
		FROM folders d LEFT JOIN folders p ON p.profile_id=d.profile_id AND p.id=d.original_parent_id
		WHERE d.profile_id=$1 AND d.deleted_at IS NOT NULL AND d.parent_id IS NULL
		UNION ALL
		SELECT n.id, n.title, false, p.name, f.type, n.deleted_at, n.editable
		FROM notes n LEFT JOIN folders p ON p.profile_id=n.profile_id AND p.id=n.original_folder_id
		LEFT JOIN files.files f ON f.id=n.file_id
		WHERE n.profile_id=$1 AND n.deleted_at IS NOT NULL AND n.folder_id IS NULL
		ORDER BY deleted_at DESC, folder DESC, id DESC`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.TrashEntry{}
	for rows.Next() {
		var e models.TrashEntry
		var editable bool
		if err := rows.Scan(&e.ID, &e.Name, &e.Folder, &e.ParentName, &e.FileType, &e.DeletedAt, &editable); err != nil {
			return nil, err
		}
		if !e.Folder {
			e.Filename = models.Filename(e.Name, editable)
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

// Отсоединяем корни, чтобы ранее удалённый файл не исчез при очистке
// его бывшей папки. Вложенные элементы сохраняют свои связи и скрыты
// из обычных запросов, в том числе при прямом обращении по id.
const subtree = `WITH RECURSIVE tree(id) AS (
	SELECT id FROM folders WHERE profile_id=$1 AND id=ANY($2)
	UNION ALL
	SELECT d.id FROM folders d JOIN tree ON d.parent_id=tree.id WHERE d.profile_id=$1
)`

func trash(tx *sql.Tx, profileID int64, roots models.Selection) error {
	_, err := tx.Exec(subtree+`,
	hidden AS (
		UPDATE folders SET deleted_at=now(),
			original_parent_id=CASE WHEN id=ANY($2) THEN parent_id END,
			parent_id=CASE WHEN id=ANY($2) THEN NULL ELSE parent_id END
		WHERE profile_id=$1 AND id IN (SELECT id FROM tree)
	)
	UPDATE notes SET deleted_at=now(),
		original_folder_id=CASE WHEN id=ANY($3) THEN folder_id END,
		folder_id=CASE WHEN id=ANY($3) THEN NULL ELSE folder_id END
	WHERE profile_id=$1 AND (id=ANY($3) OR folder_id IN (SELECT id FROM tree))`,
		profileID, roots.FolderIDs, roots.NoteIDs)
	return err
}

func (d *driveTx) changeTrash(s models.Selection, op Operation) (*models.Restored, error) {
	tx, profileID := d.Tx, d.profile
	var count int
	err := tx.QueryRow(`SELECT
		(SELECT count(*) FROM folders WHERE profile_id=$1 AND id=ANY($2) AND parent_id IS NULL AND deleted_at IS NOT NULL) +
		(SELECT count(*) FROM notes WHERE profile_id=$1 AND id=ANY($3) AND folder_id IS NULL AND deleted_at IS NOT NULL)`,
		profileID, s.FolderIDs, s.NoteIDs).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count != len(s.FolderIDs)+len(s.NoteIDs) {
		return nil, sql.ErrNoRows
	}
	if op == Purge {
		ids, err := platform.Collect[int64](tx, subtree+`
			DELETE FROM notes WHERE profile_id=$1 AND (id=ANY($3) OR folder_id IN (SELECT id FROM tree))
			RETURNING file_id`, profileID, s.FolderIDs, s.NoteIDs)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec("DELETE FROM folders WHERE profile_id=$1 AND id=ANY($2)", profileID, s.FolderIDs); err != nil {
			return nil, err
		}
		return nil, d.repo.files.Release(tx, ids)
	}

	// Сначала восстанавливаем самые поздние удаления: среди них может
	// быть исходная папка другого элемента того же выделения.
	if len(s.FolderIDs) > 0 {
		if err := restoreFolders(tx, profileID, s.FolderIDs); err != nil {
			return nil, err
		}
	}
	_, err = tx.Exec(`UPDATE notes n SET deleted_at=NULL, original_folder_id=NULL,
		folder_id=(SELECT id FROM folders WHERE profile_id=$1 AND id=n.original_folder_id AND deleted_at IS NULL)
		WHERE n.profile_id=$1 AND n.id=ANY($2)`, profileID, s.NoteIDs)
	if err != nil {
		return nil, err
	}
	result := &models.Restored{}
	result.Folders, err = folders(tx, profileID)
	if err != nil {
		return nil, err
	}
	result.Items, err = readSummaries(tx, summaries+" AND n.id=ANY($2)", profileID, s.NoteIDs)
	return result, err
}

func restoreFolders(tx *sql.Tx, profileID int64, ids []int64) error {
	rows, err := tx.Query(`SELECT id,original_parent_id,name FROM folders WHERE profile_id=$1 AND id=ANY($2)
		ORDER BY deleted_at DESC,id`, profileID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	var roots []models.Folder
	for rows.Next() {
		var f models.Folder
		if err := rows.Scan(&f.ID, &f.ParentID, &f.Name); err != nil {
			return err
		}
		roots = append(roots, f)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = tx.Exec(subtree+`,
	restored AS (
		UPDATE folders SET deleted_at=NULL WHERE profile_id=$1 AND parent_id IS NOT NULL AND id IN (SELECT id FROM tree)
	)
	UPDATE notes SET deleted_at=NULL WHERE profile_id=$1 AND folder_id IN (SELECT id FROM tree)`, profileID, ids)
	if err != nil {
		return err
	}

	for _, f := range roots {
		if err := checkFolder(tx, profileID, f.ParentID); err == sql.ErrNoRows {
			f.ParentID = nil
		} else if err != nil {
			return err
		}
		name := f.Name
		for i := 1; ; i++ {
			var exists bool
			err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM folders WHERE profile_id=$1
				AND parent_id IS NOT DISTINCT FROM $2::bigint AND name=$3 AND deleted_at IS NULL)`, profileID, f.ParentID, name).Scan(&exists)
			if err != nil {
				return err
			}
			if !exists {
				break
			}
			suffix := fmt.Sprintf(" (восстановлено %d)", i)
			base := []rune(f.Name)
			name = string(base[:min(len(base), 120-len([]rune(suffix)))]) + suffix
		}
		if _, err := tx.Exec(`UPDATE folders SET deleted_at=NULL,original_parent_id=NULL,parent_id=$3,name=$4
			WHERE profile_id=$1 AND id=$2`, profileID, f.ID, f.ParentID, name); err != nil {
			return err
		}
	}
	return nil
}
