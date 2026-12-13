package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type PersonalTaskMessageRepo struct {
	db *sql.DB
}

func NewPersonalTaskMessageRepo(db *sql.DB) *PersonalTaskMessageRepo {
	return &PersonalTaskMessageRepo{db: db}
}

func (r *PersonalTaskMessageRepo) Create(m *models.PersonalTaskMessage) error {
	// вставляем сообщение, получаем id и время отправки
	return r.db.QueryRow(
		`INSERT INTO personal_task_messages (task_id, author_id, text, file_id, file_name, file_type, file_size)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		m.TaskID, m.AuthorID, m.Text, m.FileID, m.FileName, m.FileType, m.FileSize,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *PersonalTaskMessageRepo) GetByID(id int64) (*models.PersonalTaskMessage, error) {
	// ищем сообщение по id и раскладываем колонки по полям
	var m models.PersonalTaskMessage
	err := r.db.QueryRow(
		`SELECT id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM personal_task_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// Сообщения задачи по порядку отправки, не больше limit:
//   - afterID > 0 — первые после afterID (новые);
//   - иначе — последние до beforeID (0 — самые последние);
//   - q не пустой — только сообщения с этим текстом.
func (r *PersonalTaskMessageRepo) List(taskID, afterID, beforeID int64, q string, limit int) ([]*models.PersonalTaskMessage, error) {
	// с afterID берём первые limit после него, иначе — последние limit;
	// снаружи переворачиваем по порядку отправки
	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		   FROM personal_task_messages
		   WHERE task_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3) AND ($4 = '' OR text ILIKE $4)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $5
		 ) m ORDER BY id`, taskID, afterID, beforeID, containsPattern(q), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.PersonalTaskMessage{}
	for rows.Next() {
		var m models.PersonalTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

// Последнее сообщение каждой личной задачи, где писал authorID. Нужно списку «Сообщения».
// В личной задаче пишет только её автор, поэтому это все его личные переписки.
func (r *PersonalTaskMessageRepo) ListLast(authorID int64) ([]*models.PersonalTaskMessage, error) {
	// DISTINCT ON оставляет по одной строке на задачу — самую новую
	rows, err := r.db.Query(
		`SELECT DISTINCT ON (task_id) id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM personal_task_messages
		 WHERE author_id = $1
		 ORDER BY task_id, id DESC`, authorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.PersonalTaskMessage{}
	for rows.Next() {
		var m models.PersonalTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
