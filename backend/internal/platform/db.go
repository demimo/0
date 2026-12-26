package platform

import "database/sql"

// RowQuerier позволяет выполнять один и тот же INSERT ... RETURNING через *sql.DB и *sql.Tx.
type RowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}
