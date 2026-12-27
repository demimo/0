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
)

// Apply меняет всё выделение в одной транзакции. Блокировка общая для
// профиля: два одновременных переноса A в B и B в A не должны создать цикл.
func (r *NoteRepo) Apply(profileID int64, op Operation, selection models.Selection, target *int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = tx.QueryRow(`SELECT profile_id FROM counters WHERE profile_id = $1 FOR UPDATE`, profileID).Scan(&profileID)
	if err != nil {
		return err
	}

	var tree []models.Folder
	if len(selection.FolderIDs) != 0 {
		tree, err = folders(tx, profileID)
		if err != nil {
			return err
		}
	}
	roots, err := selectionRoots(tx, profileID, tree, selection, target)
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
		err = copySelection(tx, profileID, tree, roots, target)
	case Delete:
		_, err = tx.Exec(`DELETE FROM notes WHERE profile_id = $1 AND id = ANY($2)`, profileID, roots.NoteIDs)
		if err == nil {
			_, err = tx.Exec(`DELETE FROM folders WHERE profile_id = $1 AND id = ANY($2)`, profileID, roots.FolderIDs)
		}
	}
	if err != nil {
		return mapFolderError(err)
	}
	return tx.Commit()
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
	rows, err := tx.Query(`SELECT id, folder_id FROM notes WHERE profile_id = $1 AND id = ANY($2) FOR UPDATE`, profileID, s.NoteIDs)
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

func copySelection(tx *sql.Tx, profileID int64, tree []models.Folder, roots models.Selection, target *int64) error {
	_, err := tx.Exec(
		`INSERT INTO notes (profile_id, folder_id, title, content)
		 SELECT profile_id, $3, CASE WHEN folder_id IS NOT DISTINCT FROM $3 THEN left(title, 112) || ' (копия)' ELSE title END, content
		 FROM notes WHERE profile_id = $1 AND id = ANY($2) ORDER BY id`, profileID, roots.NoteIDs, target)
	if err != nil || len(roots.FolderIDs) == 0 {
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
	// Обходим от родителей к детям. Тексты копируем внутри БД, включая
	// заметки, которые клиент ещё не загрузил.
	queue := roots.FolderIDs
	copies := make(map[int64]int64)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		f := byID[id]
		parent, name := target, f.Name
		if f.ParentID != nil && copies[*f.ParentID] != 0 {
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
		_, err = tx.Exec(
			`INSERT INTO notes (profile_id, folder_id, title, content)
			 SELECT profile_id, $3, title, content FROM notes WHERE profile_id = $1 AND folder_id = $2 ORDER BY id`, profileID, id, newID)
		if err != nil {
			return err
		}
		copies[id] = newID
		queue = append(queue, children[id]...)
	}
	return nil
}
