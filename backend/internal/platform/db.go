package platform

import "database/sql"

type RowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}
