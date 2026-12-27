package repository

import (
	"database/sql"
	"errors"
	"net/http"

	"backend/internal/note/models"
	"backend/internal/platform"

	"github.com/jackc/pgx/v5/pgconn"
)

func mapFolderError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23503":
			return sql.ErrNoRows
		case "23505":
			return platform.NewError(http.StatusConflict, "папка с таким именем уже существует")
		}
	}
	return err
}

func (r *NoteRepo) Folders(profileID int64) ([]models.Folder, error) {
	return folders(r.db, profileID)
}

type querier interface {
	Query(string, ...any) (*sql.Rows, error)
}

func folders(db querier, profileID int64) ([]models.Folder, error) {
	rows, err := db.Query(`SELECT id, parent_id, name FROM folders WHERE profile_id = $1 AND deleted_at IS NULL ORDER BY name, id`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Folder{}
	for rows.Next() {
		var folder models.Folder
		if err := rows.Scan(&folder.ID, &folder.ParentID, &folder.Name); err != nil {
			return nil, err
		}
		list = append(list, folder)
	}
	return list, rows.Err()
}

func (r *NoteRepo) CreateFolder(profileID int64, parentID *int64, name string) (*models.Folder, error) {
	var folder models.Folder
	err := r.change(profileID, func(tx *driveTx) error {
		if err := checkFolder(tx.Tx, profileID, parentID); err != nil {
			return err
		}
		err := tx.QueryRow(
			`INSERT INTO folders (profile_id, parent_id, name) VALUES ($1, $2, $3)
			RETURNING id, parent_id, name`, profileID, parentID, name,
		).Scan(&folder.ID, &folder.ParentID, &folder.Name)
		if err != nil {
			return err
		}
		return tx.sync(models.Selection{FolderIDs: []int64{folder.ID}}, false)
	})
	return &folder, err
}

func (r *NoteRepo) RenameFolder(profileID, id int64, name string) error {
	return r.change(profileID, func(tx *driveTx) error {
		err := tx.QueryRow(
			`UPDATE folders SET name = $3 WHERE profile_id = $1 AND id = $2 AND deleted_at IS NULL RETURNING id`,
			profileID, id, name,
		).Scan(&id)
		if err != nil {
			return err
		}
		return tx.sync(models.Selection{FolderIDs: []int64{id}}, false)
	})
}
