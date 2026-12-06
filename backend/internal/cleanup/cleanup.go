// Package cleanup — фоновая чистка «сирот».
//
// Модули удаляют только свои записи и ничего не знают друг о друге. То, что
// осталось от удалённого, раз в интервал удаляет этот скрипт: проходит по таблицам
// всех модулей и удаляет записи, которые ссылаются на то, чего уже нет.
// Это единственное место, где запросы смотрят в чужие схемы.
//
// Сообщения и задачи компаний, которые написал или ведёт удалённый профиль,
// остаются — в них автор показывается как «Удалённый пользователь».
package cleanup

import (
	"database/sql"
	"log"
	"time"

	"backend/internal/platform/files"
)

type Cleanup struct {
	db      *sql.DB // подключение без схемы: все таблицы пишутся со схемой
	storage *files.Storage
}

func New(db *sql.DB, storage *files.Storage) *Cleanup {
	return &Cleanup{db: db, storage: storage}
}

// Запускает чистку каждые interval. Работает бесконечно — запускать в горутине.
func (c *Cleanup) Start(interval time.Duration) {
	// файл сохраняется чуть раньше сообщения, а компания — чуть раньше владельца;
	// поэтому трогаем только файлы и компании старше начала прошлого прохода —
	// их сообщения и владельцы точно успели записаться
	before := time.Now()

	for {
		time.Sleep(interval)
		now := time.Now()

		// чистим; ошибку только пишем в лог — следующий проход попробует снова
		err := c.Run(before)
		if err != nil {
			log.Printf("чистка: %v", err)
		}

		before = now
	}
}

// Один проход чистки, сверху вниз: сначала то, от чего зависят другие.
// Файлы и компании новее before не трогает.
func (c *Cleanup) Run(before time.Time) error {
	// истёкшие сессии входа
	_, err := c.db.Exec(`DELETE FROM users.sessions WHERE expires_at < now()`)
	if err != nil {
		return err
	}

	// участие удалённых профилей в компаниях
	_, err = c.db.Exec(
		`DELETE FROM companies.members m
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.profile_id)`,
	)
	if err != nil {
		return err
	}

	// личные задачи удалённых профилей
	_, err = c.db.Exec(
		`DELETE FROM tasks.personal_tasks t
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = t.author_id)`,
	)
	if err != nil {
		return err
	}

	// компании, владелец которых удалил аккаунт; участники удалятся каскадом
	_, err = c.db.Exec(
		`DELETE FROM companies.companies c
		 WHERE c.created_at < $1
		   AND NOT EXISTS (SELECT 1 FROM companies.members m WHERE m.company_id = c.id AND m.role = 'owner')`,
		before,
	)
	if err != nil {
		return err
	}

	// задачи удалённых компаний
	_, err = c.db.Exec(
		`DELETE FROM tasks.company_tasks t
		 WHERE NOT EXISTS (SELECT 1 FROM companies.companies c WHERE c.id = t.company_id)`,
	)
	if err != nil {
		return err
	}

	// сообщения общих чатов удалённых компаний
	_, err = c.db.Exec(
		`DELETE FROM chats.company_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM companies.companies c WHERE c.id = m.company_id)`,
	)
	if err != nil {
		return err
	}

	// сообщения удалённых задач компаний
	_, err = c.db.Exec(
		`DELETE FROM chats.company_task_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM tasks.company_tasks t WHERE t.id = m.task_id)`,
	)
	if err != nil {
		return err
	}

	// сообщения удалённых личных задач
	_, err = c.db.Exec(
		`DELETE FROM chats.personal_task_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM tasks.personal_tasks t WHERE t.id = m.task_id)`,
	)
	if err != nil {
		return err
	}

	// личные переписки, где оба собеседника удалили аккаунт
	_, err = c.db.Exec(
		`DELETE FROM chats.direct_messages m
		 WHERE NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.author_id)
		   AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.id = m.recipient_id)`,
	)
	if err != nil {
		return err
	}

	// файлы, которые не прикреплены ни к одному сообщению и не стоят аватаром:
	// сообщение удалили или аватар заменили; получаем их ключи в хранилище
	rows, err := c.db.Query(
		`DELETE FROM files.files f
		 WHERE f.created_at < $1
		   AND NOT EXISTS (SELECT 1 FROM users.profiles p WHERE p.avatar_file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.company_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.direct_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.company_task_messages m WHERE m.file_id = f.id)
		   AND NOT EXISTS (SELECT 1 FROM chats.personal_task_messages m WHERE m.file_id = f.id)
		 RETURNING f.key`,
		before,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	// собираем ключи
	keys := []string{}
	for rows.Next() {
		var key string
		err := rows.Scan(&key)
		if err != nil {
			return err
		}
		keys = append(keys, key)
	}
	err = rows.Err()
	if err != nil {
		return err
	}

	// удаляем байты этих файлов из хранилища
	return c.storage.Delete(keys)
}
