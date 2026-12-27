package repository

import (
	"database/sql"
	"fmt"
	"time"

	"backend/internal/platform"
)

// Неподтверждённые и уже использованные ссылки на PUT могут оставаться
// действительными до expires_at. До этого момента не забываем их ключи.
func (r *FileRepo) ExpireUploads(before time.Time) error {
	_, err := r.db.Exec(`WITH expired AS (
		DELETE FROM uploads WHERE expires_at < $1 RETURNING id
	) INSERT INTO retired_objects (key) SELECT 'uploads/' || id FROM expired ON CONFLICT DO NOTHING`, before)
	return err
}

// Убираем метаданные и ставим объект в очередь атомарно. Проверяем
// также старые сообщения личных задач и файлы в корзине.
const retireUnused = `WITH unused AS (
		DELETE FROM files.files f WHERE %s
			AND NOT EXISTS (SELECT 1 FROM notes.notes n WHERE n.file_id=f.id)
			AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.avatar_file_id=f.id)
			AND NOT EXISTS (SELECT 1 FROM chats.company_messages m WHERE m.file_id=f.id)
			AND NOT EXISTS (SELECT 1 FROM chats.direct_messages m WHERE m.file_id=f.id)
			AND NOT EXISTS (SELECT 1 FROM chats.company_task_messages m WHERE m.file_id=f.id)
			AND NOT EXISTS (SELECT 1 FROM chats.personal_task_messages m WHERE m.file_id=f.id)
		RETURNING key
	) INSERT INTO files.retired_objects (key) SELECT key FROM unused`

func (r *FileRepo) RetireUnused(before time.Time) error {
	_, err := r.db.Exec(fmt.Sprintf(retireUnused, "f.created_at < $1"), before)
	return err
}

func (r *FileRepo) Release(tx *sql.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(fmt.Sprintf(retireUnused, "f.id=ANY($1)"), ids)
	return err
}

func (r *FileRepo) Retire(tx *sql.Tx, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	_, err := tx.Exec("INSERT INTO files.retired_objects (key) SELECT unnest($1::text[])", keys)
	return err
}

func (r *FileRepo) DeleteRetired(before time.Time, remove func(string) error) error {
	var firstErr error
	err := r.InTx(func(tx *sql.Tx) error {
		keys, err := platform.Collect[string](tx, `SELECT key FROM retired_objects
			WHERE retired_at < $1 ORDER BY retired_at LIMIT 500 FOR UPDATE SKIP LOCKED`, before)
		if err != nil || len(keys) == 0 {
			return err
		}
		var done, retry []string
		for _, key := range keys {
			if err := remove(key); err != nil {
				if firstErr == nil {
					firstErr = err
				}
				retry = append(retry, key)
			} else {
				done = append(done, key)
			}
		}
		if _, err := tx.Exec("DELETE FROM retired_objects WHERE key=ANY($1)", done); err != nil {
			return err
		}
		if len(retry) > 0 {
			// Не блокируем следующие партии при длительной ошибке одного объекта.
			if _, err := tx.Exec("UPDATE retired_objects SET retired_at=clock_timestamp() WHERE key=ANY($1)", retry); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return firstErr
}
