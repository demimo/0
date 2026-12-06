// Package files — хранение файлов: байты в S3, сведения о файле — в таблице files.files.
//
// Только CRUD: сохранить, получить, удалить. Чьи это файлы и кто может их видеть,
// пакет не знает — это решают модули, которые к файлам ведут (например, сообщения).
package files

import (
	"database/sql"
	"fmt"
	"io"
	"time"

	"backend/internal/platform"
)

// File — сохранённый файл.
type File struct {
	ID        int64     `json:"id"`
	Key       string    `json:"-"` // имя в хранилище; наружу не отдаём
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Size      int64     `json:"size"`
	AuthorID  int64     `json:"author_id"` // профиль того, кто загрузил
	CreatedAt time.Time `json:"created_at"`
}

// Upload — файл, который пришёл в запросе и ещё не сохранён.
type Upload struct {
	Reader io.Reader // байты файла
	Name   string    // исходное имя, например "отчёт.pdf"
	Type   string    // например "image/png"
	Size   int64     // размер в байтах
}

// Files — сохранённые файлы: таблица files.files и байты в хранилище.
type Files struct {
	db      *sql.DB // подключение со схемой files
	storage *Storage
	quota   int64 // сколько байт может занять один пользователь
}

func New(db *sql.DB, storage *Storage, quota int64) *Files {
	return &Files{db: db, storage: storage, quota: quota}
}

// Возвращает, сколько байт занимают файлы пользователя и сколько ему можно.
func (f *Files) Usage(authorID int64) (used, quota int64, err error) {
	err = f.db.QueryRow(
		`SELECT COALESCE(SUM(size), 0) FROM files WHERE author_id = $1`, authorID,
	).Scan(&used)
	return used, f.quota, err
}

// Кладёт байты в хранилище и записывает файл в базу.
// Не влезает в место пользователя — ошибка 413, в хранилище ничего не попадает.
func (f *Files) Save(authorID int64, upload Upload) (*File, error) {
	// всё делаем в транзакции под блокировкой пользователя: две загрузки одновременно
	// идут по очереди и не превысят место вдвоём
	tx, err := f.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`SELECT pg_advisory_xact_lock($1)`, authorID)
	if err != nil {
		return nil, err
	}

	// считаем, сколько уже занято
	var used int64
	err = tx.QueryRow(
		`SELECT COALESCE(SUM(size), 0) FROM files WHERE author_id = $1`, authorID,
	).Scan(&used)
	if err != nil {
		return nil, err
	}

	// новый файл не влезает — отказываем
	if used+upload.Size > f.quota {
		return nil, platform.NewError(413, fmt.Sprintf(
			"недостаточно места: занято %d МБ из %d МБ", used>>20, f.quota>>20,
		))
	}

	// кладём байты в хранилище
	key, err := f.storage.Put(upload.Reader, upload.Size, upload.Type)
	if err != nil {
		return nil, err
	}

	// записываем файл в бд
	file := &File{
		Key:      key,
		Name:     upload.Name,
		Type:     upload.Type,
		Size:     upload.Size,
		AuthorID: authorID,
	}
	err = tx.QueryRow(
		`INSERT INTO files (key, name, type, size, author_id)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		file.Key, file.Name, file.Type, file.Size, file.AuthorID,
	).Scan(&file.ID, &file.CreatedAt)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		// в базу не записался — убираем байты, чтобы не висели в хранилище
		f.storage.Delete([]string{key})
		return nil, err
	}

	return file, nil
}

// Возвращает файл и открывает его байты для чтения. Закрыть после чтения обязательно.
func (f *Files) Get(id int64) (*File, io.ReadCloser, error) {
	// ищем файл по id и раскладываем колонки по полям
	var file File
	err := f.db.QueryRow(
		`SELECT id, key, name, type, size, author_id, created_at
		 FROM files WHERE id = $1`, id,
	).Scan(&file.ID, &file.Key, &file.Name, &file.Type, &file.Size, &file.AuthorID, &file.CreatedAt)
	if err != nil {
		return nil, nil, err
	}

	// открываем байты в хранилище
	reader, err := f.storage.Get(file.Key)
	if err != nil {
		return nil, nil, err
	}

	return &file, reader, nil
}

// Удаляет файлы: записи из базы и байты из хранилища.
func (f *Files) Delete(ids []int64) error {
	// удалять нечего
	if len(ids) == 0 {
		return nil
	}

	// удаляем записи и сразу получаем ключи
	rows, err := f.db.Query(`DELETE FROM files WHERE id = ANY($1) RETURNING key`, ids)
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

	// удаляем байты из хранилища
	return f.storage.Delete(keys)
}
