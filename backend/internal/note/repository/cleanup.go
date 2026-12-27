package repository

import (
	"database/sql"
	"time"

	"backend/internal/platform"
)

func (r *NoteRepo) DeleteProfileData(tx *sql.Tx, profileID int64) error {
	// Внутри схемы папки и заметки связаны со счётчиком через ON DELETE CASCADE.
	ids, err := platform.Collect[int64](tx, "SELECT file_id FROM notes.notes WHERE profile_id=$1 AND file_id IS NOT NULL", profileID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM notes.counters WHERE profile_id=$1", profileID); err != nil {
		return err
	}
	return r.files.Release(tx, ids)
}

func (r *NoteRepo) Cleanup(before time.Time) error {
	return platform.InTx(r.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM counters c
			WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id=c.profile_id)`); err != nil {
			return err
		}
		// Маркеры удалённых папок и заявки, оставшиеся от прежних версий диска.
		keys, err := platform.Collect[string](tx, `DELETE FROM retired_objects WHERE key IN (
			SELECT key FROM retired_objects WHERE retired_at < $1
			ORDER BY retired_at LIMIT 500 FOR UPDATE SKIP LOCKED
		) RETURNING key`, before)
		if err != nil {
			return err
		}
		return r.files.Retire(tx, keys)
	})
}
