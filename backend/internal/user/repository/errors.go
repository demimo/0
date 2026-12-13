package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrDuplicate — значение уже занято (например, логин).
var ErrDuplicate = errors.New("значение уже занято")

// uniqueViolation — код ошибки Postgres «нарушена уникальность».
const uniqueViolation = "23505"

// Превращает ошибку уникальности Postgres в ErrDuplicate.
func mapErr(err error) error {
	// пытаемся достать из ошибки ошибку Postgres
	var pgErr *pgconn.PgError
	isPostgresError := errors.As(err, &pgErr)

	// нарушена уникальность — значение уже занято
	if isPostgresError && pgErr.Code == uniqueViolation {
		return ErrDuplicate
	}

	// остальные ошибки отдаём как есть
	return err
}
