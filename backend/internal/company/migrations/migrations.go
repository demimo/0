// Package migrations — изменения схемы companies по порядку: 001_init.sql, 002_….sql и т. д.
// Файлы вшиваются в программу и применяются при старте (platform.Migrate).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
