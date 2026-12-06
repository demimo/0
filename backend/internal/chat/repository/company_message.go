package repository

import (
	"database/sql"

	"backend/internal/chat/models"
)

type CompanyMessageRepo struct {
	db *sql.DB
}

func NewCompanyMessageRepo(db *sql.DB) *CompanyMessageRepo {
	return &CompanyMessageRepo{db: db}
}

func (r *CompanyMessageRepo) Create(m *models.CompanyMessage) error {
	// вставляем сообщение, получаем id и время отправки
	return r.db.QueryRow(
		`INSERT INTO company_messages (company_id, author_id, text, file_id, file_name, file_type, file_size)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		m.CompanyID, m.AuthorID, m.Text, m.FileID, m.FileName, m.FileType, m.FileSize,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *CompanyMessageRepo) GetByID(id int64) (*models.CompanyMessage, error) {
	// ищем сообщение по id и раскладываем колонки по полям
	var m models.CompanyMessage
	err := r.db.QueryRow(
		`SELECT id, company_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		 FROM company_messages WHERE id = $1`, id,
	).Scan(&m.ID, &m.CompanyID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// Сообщения компании по порядку отправки, не больше limit:
//   - afterID > 0 — первые после afterID (новые);
//   - иначе — последние до beforeID (0 — самые последние);
//   - q не пустой — только сообщения с этим текстом.
func (r *CompanyMessageRepo) List(companyID, afterID, beforeID int64, q string, limit int) ([]*models.CompanyMessage, error) {
	// с afterID берём первые limit после него, иначе — последние limit;
	// снаружи переворачиваем по порядку отправки
	rows, err := r.db.Query(
		`SELECT * FROM (
		   SELECT id, company_id, author_id, text, file_id, file_name, file_type, file_size, created_at
		   FROM company_messages
		   WHERE company_id = $1 AND id > $2 AND ($3::bigint = 0 OR id < $3) AND ($4 = '' OR text ILIKE $4)
		   ORDER BY CASE WHEN $2 > 0 THEN id ELSE -id END LIMIT $5
		 ) m ORDER BY id`, companyID, afterID, beforeID, containsPattern(q), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// читаем каждую строку в сообщение и добавляем в список
	list := []*models.CompanyMessage{}
	for rows.Next() {
		var m models.CompanyMessage
		err := rows.Scan(&m.ID, &m.CompanyID, &m.AuthorID, &m.Text, &m.FileID, &m.FileName, &m.FileType, &m.FileSize, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &m)
	}

	return list, rows.Err()
}
