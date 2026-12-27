package repository

import (
	"database/sql"
	"time"

	"backend/internal/file/models"
)

func (r *FileRepo) ReserveUpload(authorID int64, upload models.Upload, expires time.Time, check func(int64, int) error) error {
	return r.InTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("SELECT pg_advisory_xact_lock($1)", authorID); err != nil {
			return err
		}
		var pending int64
		var count int
		err := tx.QueryRow(`SELECT COALESCE(SUM(size), 0), COUNT(*) FROM uploads
			WHERE author_id=$1 AND NOT consumed AND expires_at > now()`, authorID).Scan(&pending, &count)
		if err != nil {
			return err
		}
		if err := check(pending, count); err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO uploads (id, author_id, name, type, size, expires_at)
			VALUES ($1,$2,$3,$4,$5,$6)`, upload.ID, authorID, upload.Name, upload.Type, upload.Size, expires)
		return err
	})
}

// Привязка к сообщению, профилю или заметке и использование заявки атомарны.
func (r *FileRepo) ClaimUpload(tx *sql.Tx, authorID int64, id string) (*models.Upload, error) {
	u := &models.Upload{ID: id}
	err := tx.QueryRow(`UPDATE files.uploads SET consumed=true
		WHERE id=$1 AND author_id=$2 AND NOT consumed AND expires_at > clock_timestamp()
		RETURNING name, type, size`, id, authorID).Scan(&u.Name, &u.Type, &u.Size)
	if err != nil {
		return nil, err
	}
	// Удаляем временную копию после фиксации транзакции. На случай повторного PUT
	// оставляем заявку до истечения срока ссылки.
	return u, r.Retire(tx, []string{u.Key()})
}

// При откате транзакции новая копия останется в очереди на удаление.
func (r *FileRepo) ReserveObject(tx *sql.Tx, key string) error {
	if _, err := r.db.Exec("INSERT INTO retired_objects (key) VALUES ($1)", key); err != nil {
		return err
	}
	return tx.QueryRow("DELETE FROM files.retired_objects WHERE key=$1 RETURNING key", key).Scan(&key)
}
