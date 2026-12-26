package cleanup

import (
	"database/sql"
	"log"
	"time"

	fileservice "backend/internal/file/service"
)

type Cleanup struct {
	db          *sql.DB
	fileService *fileservice.FileService
}

func New(db *sql.DB, fileService *fileservice.FileService) *Cleanup {
	return &Cleanup{db: db, fileService: fileService}
}

func (c *Cleanup) Start(interval time.Duration) {

	before := time.Now()

	for {
		time.Sleep(interval)
		now := time.Now()

		err := c.Run(before)
		if err != nil {
			log.Printf("чистка: %v", err)
		}

		before = now
	}
}

func (c *Cleanup) Run(before time.Time) error {

	_, err := c.db.Exec(`DELETE FROM users.sessions WHERE expires_at < now()`)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM companies.members m
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.profile_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM notes.counters c
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = c.profile_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM tasks.personal_tasks t
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = t.author_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM companies.companies c
		 WHERE c.created_at < $1
		   AND NOT EXISTS (SELECT 1 FROM companies.members m WHERE m.company_id = c.id AND m.role = 'owner')`,
		before,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM tasks.company_tasks t
		 WHERE NOT EXISTS (SELECT 1 FROM companies.companies c WHERE c.id = t.company_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM chats.company_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM companies.companies c WHERE c.id = m.company_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM chats.company_task_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM tasks.company_tasks t WHERE t.id = m.task_id)`,
	)
	if err != nil {
		return err
	}

	// Старые сообщения и их вложения хранятся до удаления личной задачи.
	_, err = c.db.Exec(
		`DELETE FROM chats.personal_task_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM tasks.personal_tasks t WHERE t.id = m.task_id)`,
	)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(
		`DELETE FROM chats.direct_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.author_id)
		   AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.recipient_id)`,
	)
	if err != nil {
		return err
	}

	rows, err := c.db.Query(
		`SELECT f.id FROM files.files f
		 WHERE f.created_at < $1
		   AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.avatar_file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.company_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.direct_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.company_task_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.personal_task_messages m WHERE m.file_id = f.id)`,
		before,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		err := rows.Scan(&id)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	if err != nil {
		return err
	}

	return c.fileService.Delete(ids)
}
