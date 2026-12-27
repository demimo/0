package repository

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestCleanupRetriesExpiredUploads(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("для проверки очереди нужен TEST_DATABASE_URL")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Только временные таблицы на одном соединении.
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TEMP TABLE uploads (id text PRIMARY KEY, expires_at timestamptz NOT NULL);
		CREATE TEMP TABLE retired_objects (key text PRIMARY KEY, retired_at timestamptz DEFAULT clock_timestamp());
		INSERT INTO uploads VALUES ('active',now()+interval '1 hour'),('expired',now()-interval '1 hour');
		INSERT INTO retired_objects (key) VALUES ('old')`)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewFileRepo(db)
	if err := repo.ExpireUploads(time.Now()); err != nil {
		t.Fatal(err)
	}
	var active string
	if err := db.QueryRow("SELECT string_agg(id, ',') FROM uploads").Scan(&active); err != nil || active != "active" {
		t.Fatalf("действующая заявка: %s, ошибка %v", active, err)
	}
	failure := errors.New("недоступно S3")
	attempts := map[string]int{}
	remove := func(key string) error {
		attempts[key]++
		if key == "uploads/expired" && attempts[key] == 1 {
			return failure
		}
		return nil
	}
	before := time.Now().Add(time.Minute)
	if err := repo.DeleteRetired(before, remove); !errors.Is(err, failure) {
		t.Fatalf("ожидали ошибку хранилища, получено %v", err)
	}
	for range 2 {
		if err := repo.DeleteRetired(before, remove); err != nil {
			t.Fatal(err)
		}
	}
	if attempts["old"] != 1 || attempts["uploads/expired"] != 2 || len(attempts) != 2 {
		t.Fatalf("повторное удаление: %v", attempts)
	}
}
