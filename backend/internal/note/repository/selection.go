package repository

import (
	"database/sql"
	"fmt"
	"net/http"

	"backend/internal/note/models"
	"backend/internal/platform"
)

type Operation int

const (
	Move Operation = iota
	Copy
	Delete
	Restore
	Purge
)

// Для отмены группового переноса возвращаем элементы в разные папки
// в одной транзакции. После каждого шага проверяем уже изменённое дерево.
func (r *NoteRepo) Apply(profileID int64, op Operation, groups []models.Destination) (any, error) {
	var result any
	err := r.change(profileID, func(drive *driveTx) error {
		tx := drive.Tx
		var affected models.Selection
		for _, group := range groups {
			s, target := group.Selection, group.FolderID
			if op == Restore || op == Purge {
				var err error
				result, err = changeTrash(tx, profileID, s, op)
				if err == nil && op == Restore {
					return drive.sync(s, false)
				}
				return err
			}
			if err := checkFolder(tx, profileID, target); err != nil {
				return err
			}
			var tree []models.Folder
			if len(s.FolderIDs) != 0 {
				var err error
				tree, err = folders(tx, profileID)
				if err != nil {
					return err
				}
			}
			roots, err := selectionRoots(tx, profileID, tree, s, target)
			if err != nil {
				return err
			}
			switch op {
			case Move:
				_, err = tx.Exec(`UPDATE folders SET parent_id = $3 WHERE profile_id = $1 AND id = ANY($2)`, profileID, roots.FolderIDs, target)
				if err == nil {
					_, err = tx.Exec(`UPDATE notes SET folder_id = $3 WHERE profile_id = $1 AND id = ANY($2)`, profileID, roots.NoteIDs, target)
				}
			case Copy:
				var created models.Selection
				err = copySelection(tx, profileID, tree, roots, target, &created)
				result = created
				roots = created
			case Delete:
				err = trash(tx, profileID, roots)
			}
			if err != nil {
				return err
			}
			affected.FolderIDs = append(affected.FolderIDs, roots.FolderIDs...)
			affected.NoteIDs = append(affected.NoteIDs, roots.NoteIDs...)
		}
		return drive.sync(affected, op == Copy)
	})
	return result, err
}

// Дочерние элементы выбранной папки уже переносятся вместе с ней.
func selectionRoots(tx *sql.Tx, profileID int64, tree []models.Folder, s models.Selection, target *int64) (models.Selection, error) {
	var roots models.Selection
	parents := make(map[int64]*int64, len(tree))
	for _, f := range tree {
		parents[f.ID] = f.ParentID
	}
	selected := make(map[int64]bool, len(s.FolderIDs))
	for _, id := range s.FolderIDs {
		if _, ok := parents[id]; !ok {
			return roots, sql.ErrNoRows
		}
		selected[id] = true
	}
	inside := func(parent *int64) bool {
		for parent != nil {
			if selected[*parent] {
				return true
			}
			parent = parents[*parent]
		}
		return false
	}
	if inside(target) {
		return roots, platform.NewError(http.StatusBadRequest, "нельзя поместить папку внутрь самой себя")
	}
	for id := range selected {
		if !inside(parents[id]) {
			roots.FolderIDs = append(roots.FolderIDs, id)
		}
	}
	if len(s.NoteIDs) == 0 {
		return roots, nil
	}
	rows, err := tx.Query(`SELECT id, folder_id FROM notes WHERE profile_id = $1 AND id = ANY($2) AND deleted_at IS NULL FOR UPDATE`, profileID, s.NoteIDs)
	if err != nil {
		return roots, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var id int64
		var folder *int64
		if err := rows.Scan(&id, &folder); err != nil {
			return roots, err
		}
		count++
		if !inside(folder) {
			roots.NoteIDs = append(roots.NoteIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		return roots, err
	}
	if count != len(s.NoteIDs) {
		return roots, sql.ErrNoRows
	}
	return roots, nil
}

func copySelection(tx *sql.Tx, profileID int64, tree []models.Folder, roots models.Selection, target *int64, created *models.Selection) error {
	rows, err := tx.Query(
		`INSERT INTO notes (profile_id, folder_id, title, content, file_id, editable, preview)
		 SELECT profile_id, $3, CASE
			WHEN folder_id IS DISTINCT FROM $3 THEN title
			WHEN NOT editable THEN 'Копия ' || right(title, 114)
			WHEN lower(right(title, 4)) = '.txt' THEN left(left(title, -4), 108) || ' (копия).txt'
			ELSE left(title, 112) || ' (копия)'
		 END, '', file_id, editable, preview
		 FROM notes WHERE profile_id = $1 AND id = ANY($2) ORDER BY id RETURNING id`, profileID, roots.NoteIDs, target)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		created.NoteIDs = append(created.NoteIDs, id)
	}
	if err := rows.Err(); err != nil || len(roots.FolderIDs) == 0 {
		return err
	}

	byID := make(map[int64]models.Folder)
	children := make(map[int64][]int64)
	taken := make(map[string]bool)
	for _, f := range tree {
		byID[f.ID] = f
		if f.ParentID != nil {
			children[*f.ParentID] = append(children[*f.ParentID], f.ID)
		}
		if (target == nil && f.ParentID == nil) || (target != nil && f.ParentID != nil && *target == *f.ParentID) {
			taken[f.Name] = true
		}
	}
	// Обходим от родителей к детям. До записи в S3 file_id хранит
	// ссылку на исходный объект, в том числе для незагруженных клиентом заметок.
	queue := roots.FolderIDs
	copies := make(map[int64]int64)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		f := byID[id]
		parent, name := target, f.Name
		isRoot := f.ParentID == nil || copies[*f.ParentID] == 0
		if !isRoot {
			p := copies[*f.ParentID]
			parent = &p
		} else {
			for i := 1; taken[name]; i++ {
				suffix := fmt.Sprintf(" (копия %d)", i)
				base := []rune(f.Name)
				name = string(base[:min(len(base), 120-len([]rune(suffix)))]) + suffix
			}
			taken[name] = true
		}
		var newID int64
		err := tx.QueryRow(`INSERT INTO folders (profile_id, parent_id, name) VALUES ($1, $2, $3) RETURNING id`, profileID, parent, name).Scan(&newID)
		if err != nil {
			return err
		}
		if isRoot {
			created.FolderIDs = append(created.FolderIDs, newID)
		}
		_, err = tx.Exec(
			`INSERT INTO notes (profile_id, folder_id, title, content, file_id, editable, preview)
			 SELECT profile_id, $3, title, '', file_id, editable, preview FROM notes WHERE profile_id = $1 AND folder_id = $2 ORDER BY id`, profileID, id, newID)
		if err != nil {
			return err
		}
		copies[id] = newID
		queue = append(queue, children[id]...)
	}
	return nil
}
