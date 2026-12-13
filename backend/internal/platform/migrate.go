package platform

import (
	"database/sql"
	"embed"

	"github.com/pressly/goose/v3"
)

// Применяет ещё не применённые миграции модуля module из файлов migrations.
// Какие уже применены, база помнит в таблице public.goose_<module> — у каждого модуля
// своя, поэтому номера файлов в разных модулях не мешают друг другу.
// Новое изменение схемы — новый файл 002_что_меняем.sql с пометкой -- +goose Up.
func Migrate(db *sql.DB, module string, migrations embed.FS) error {
	// goose хранит настройки глобально, поэтому модули мигрируют по очереди;
	// схема public указана явно: внутри миграции схема по умолчанию — модуля
	goose.SetBaseFS(migrations)
	goose.SetTableName("public.goose_" + module)

	err := goose.SetDialect("postgres")
	if err != nil {
		return err
	}

	return goose.Up(db, ".")
}
