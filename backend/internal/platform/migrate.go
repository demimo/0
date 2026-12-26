package platform

import (
	"database/sql"
	"embed"

	"github.com/pressly/goose/v3"
)

func Migrate(db *sql.DB, module string, migrations embed.FS) error {

	goose.SetBaseFS(migrations)
	goose.SetTableName("public.goose_" + module)

	err := goose.SetDialect("postgres")
	if err != nil {
		return err
	}

	return goose.Up(db, ".")
}
