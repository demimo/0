package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type CompanyTaskMessageRepo struct {
	db *sql.DB
}

func NewCompanyTaskMessageRepo(db *sql.DB) *CompanyTaskMessageRepo {
	return &CompanyTaskMessageRepo{db: db}
}

func (r *CompanyTaskMessageRepo) Create(m *models.CompanyTaskMessage) error {
	// вставляем сообщение, получаем id и время отправки
	return r.db.QueryRow(
		`INSERT INTO company_task_messages (task_id, author_id, text, file_id, file_name, file_type, file_size)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		m.TaskID, m.AuthorID, m.Text, m.FileID, m.FileName, m.FileType, m.FileSize,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *CompanyTaskMessageRepo) GetByID(id int64) (*models.CompanyTaskMessage, error) {
	// ищем сообщение по id и раскладываем колонки по полям
	var m models.CompanyTaskMessage
	err := r.db.QueryRow(
		`SELECT id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM company_task_messages WHERE id = $1`, id,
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
func (r *CompanyTaskMessageRepo) List(taskID, afterID, beforeID int64, q string, limit int) ([]*models.CompanyTaskMessage, error) {
	// с afterID берём первые limit после него, иначе — последние limit;
	// снаружи переворачиваем по порядку отправки
	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		   FROM company_task_messages
		   WHERE task_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3) AND ($4 = '' OR text ILIKE $4)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $5
		 ) m ORDER BY id`, taskID, afterID, beforeID, containsPattern(q), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.CompanyTaskMessage{}
	for rows.Next() {
		var m models.CompanyTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}

// Последнее сообщение каждой задачи из taskIDs и каждой задачи, где писал authorID.
// Задачи без сообщений не попадают. Нужно списку «Сообщения».
func (r *CompanyTaskMessageRepo) ListLast(taskIDs []int64, authorID int64) ([]*models.CompanyTaskMessage, error) {
	// DISTINCT ON оставляет по одной строке на задачу — самую новую
	rows, err := r.db.Query(
		`SELECT DISTINCT ON (task_id) id, task_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM company_task_messages
		 WHERE task_id = ANY($1)
		    OR task_id IN (SELECT task_id FROM company_task_messages WHERE author_id = $2)
		 ORDER BY task_id, id DESC`, taskIDs, authorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.CompanyTaskMessage{}
	for rows.Next() {
		var m models.CompanyTaskMessage
		err := rows.Scan(&m.ID, &m.TaskID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
