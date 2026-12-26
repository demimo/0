package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrDuplicate = errors.New("значение уже занято")

const uniqueViolation = "23505"

func mapErr(err error) error {

	var pgErr *pgconn.PgError
	isPostgresError := errors.As(err, &pgErr)

	if isPostgresError && pgErr.Code == uniqueViolation {
		return ErrDuplicate
	}

	return err
}
