package tests

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestNotes(t *testing.T) {
	const path = "/me/notes"
	const content = "  план\n\tвторая строка 📝\n"
	a, _ := register(t)
	b, _ := register(t)
	expect(t, "без входа", newClient(t).do("GET", path, nil), http.StatusUnauthorized)
	expect(t, "пустой список", a.do("GET", path, nil), http.StatusOK)
	first := a.do("POST", path, map[string]string{})
	expect(t, "создание", first, http.StatusCreated)
	if first.body["title"] != "Untitled-1" || first.body["file_size"] != float64(0) {
		t.Fatalf("пустая заметка: %v", first.body)
	}
	item := fmt.Sprintf("%s/%.0f", path, first.body["id"])
	selection := map[string]any{"note_ids": []any{first.body["id"]}}
	expect(t, "чтение чужой заметки", b.do("GET", item, nil), http.StatusNotFound)
	expect(t, "изменение чужой заметки", b.do("PUT", item, map[string]string{"title": "x"}), http.StatusNotFound)
	expect(t, "удаление чужой заметки", b.do("POST", path+"/delete", selection), http.StatusNotFound)
	if len(b.do("GET", path, nil).list) != 0 {
		t.Fatal("в списке есть чужая заметка")
	}
	if b.do("POST", path, map[string]string{}).body["title"] != "Untitled-1" {
		t.Fatal("нумерация должна быть отдельной для каждого профиля")
	}

	expect(t, "пустой заголовок", a.do("PUT", item, map[string]string{"title": "  "}), http.StatusBadRequest)
	expect(t, "изменение текста", a.do("PUT", item, a.noteText(content)), http.StatusOK)
	expect(t, "переименование", a.do("PUT", item, map[string]string{"title": " План "}), http.StatusOK)
	saved := a.do("GET", item, nil)
	expect(t, "чтение", saved, http.StatusOK)
	if a.readText(saved) != content || saved.body["title"] != "План" {
		t.Fatalf("потеря данных: %v", saved.body)
	}

	second := a.do("POST", path, a.noteText(strings.Repeat("я", 200)))
	if second.body["title"] != "Untitled-2" {
		t.Fatal("неверная нумерация")
	}
	latest := a.do("GET", path+"?limit=1", nil)
	if len(latest.list) != 1 {
		t.Fatalf("неверная страница: %v", latest.list)
	}
	summary := latest.list[0].(map[string]any)
	if summary["id"] != second.body["id"] || summary["content"] != nil || summary["preview"] != strings.Repeat("я", 100) {
		t.Fatalf("неверный предпросмотр: %v", summary)
	}
	older := a.do("GET", fmt.Sprintf("%s?before_id=%.0f", path, summary["id"]), nil)
	if len(older.list) != 1 || older.list[0].(map[string]any)["id"] != first.body["id"] {
		t.Fatal("неверное продолжение списка")
	}
	expect(t, "очистка текста", a.do("PUT", item, a.noteText("")), http.StatusOK)
	if a.readText(a.do("GET", item, nil)) != "" {
		t.Fatal("текст не очищен")
	}
	expect(t, "удаление", a.do("POST", path+"/delete", selection), http.StatusNoContent)
	expect(t, "удалённая заметка", a.do("GET", item, nil), http.StatusNotFound)
}
