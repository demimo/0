package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestNoteFolders(t *testing.T) {
	const folders = "/me/note-folders"
	const notes = "/me/notes"
	a, _ := register(t)
	b, _ := register(t)
	expect(t, "без входа", newClient(t).do("GET", folders, nil), http.StatusUnauthorized)
	expect(t, "пустое имя", a.do("POST", folders, map[string]any{"name": "  "}), http.StatusBadRequest)
	create := func(name string, parent any) float64 {
		result := a.do("POST", folders, map[string]any{"name": name, "parent_id": parent})
		expect(t, "создание папки", result, http.StatusCreated)
		if result.body["parent_id"] != parent {
			t.Fatalf("неверный родитель: %v", result.body)
		}
		return result.body["id"].(float64)
	}
	root := create("Проект", nil)
	child := create("Документы", root)
	dest := create("Архив", nil)
	item := fmt.Sprintf("%s/%.0f", folders, root)
	expect(t, "дубликат", a.do("POST", folders, map[string]string{"name": " Проект "}), http.StatusConflict)
	expect(t, "чужое имя", b.do("PUT", item, map[string]string{"name": "x"}), http.StatusNotFound)
	expect(t, "переименование", a.do("PUT", item, map[string]string{"name": "Проект 2"}), http.StatusNoContent)
	expect(t, "чужой родитель", b.do("POST", folders, map[string]any{"name": "x", "parent_id": root}), http.StatusNotFound)
	expect(t, "чужая папка", b.do("POST", notes, map[string]any{"folder_id": root}), http.StatusNotFound)
	if len(b.do("GET", folders, nil).list) != 0 {
		t.Fatal("видна чужая папка")
	}

	first := a.do("POST", notes, map[string]any{"folder_id": child, "content": "вложенная"})
	second := a.do("POST", notes, map[string]any{})
	if first.body["title"] != "Untitled-1" || first.body["folder_id"] != child {
		t.Fatalf("неверная заметка в папке: %v", first.body)
	}
	firstID, secondID := first.body["id"], second.body["id"]
	if len(a.do("GET", notes+"?folder_id=0", nil).list) != 1 || len(a.do("GET", notes, nil).list) != 2 {
		t.Fatal("фильтрация корня")
	}
	firstPath := fmt.Sprintf("%s/%.0f", notes, firstID)
	expect(t, "цикл", a.do("POST", notes+"/move", map[string]any{
		"folder_ids": []any{root}, "folder_id": child,
	}), http.StatusBadRequest)
	other := b.do("POST", notes, map[string]any{}).body["id"]
	expect(t, "чужая заметка в выделении", a.do("POST", notes+"/delete", map[string]any{
		"note_ids": []any{firstID, other}, "folder_ids": []any{child},
	}), http.StatusNotFound)
	expect(t, "откат удаления", a.do("GET", firstPath, nil), http.StatusOK)
	expect(t, "чужое назначение", b.do("POST", notes+"/move", map[string]any{
		"note_ids": []any{other}, "folder_id": dest,
	}), http.StatusNotFound)

	batch := map[string]any{"note_ids": []any{firstID, secondID}, "folder_ids": []any{root, child}, "folder_id": dest}
	expect(t, "перенос", a.do("POST", notes+"/move", batch), http.StatusNoContent)
	if a.do("GET", firstPath, nil).body["folder_id"] != child {
		t.Fatal("заметка извлечена из выбранной папки")
	}
	list := a.do("GET", fmt.Sprintf("%s?folder_id=%.0f", notes, dest), nil).list
	if len(list) != 1 || list[0].(map[string]any)["id"] != secondID {
		t.Fatalf("неверное содержимое папки: %v", list)
	}
	expect(t, "копия", a.do("POST", notes+"/copy", batch), http.StatusNoContent)
	if len(a.do("GET", folders, nil).list) != 5 || len(a.do("GET", notes, nil).list) != 4 {
		t.Fatal("неверное количество копий")
	}
	expect(t, "повторный id", a.do("POST", notes+"/delete", map[string]any{
		"note_ids": []any{secondID, secondID},
	}), http.StatusBadRequest)
	expect(t, "чужая папка в выделении", b.do("POST", notes+"/delete", map[string]any{
		"folder_ids": []any{dest},
	}), http.StatusNotFound)
	expect(t, "в корень", a.do("POST", notes+"/move", map[string]any{"note_ids": []any{secondID}, "folder_id": nil}), http.StatusNoContent)
	expect(t, "удаление с содержимым", a.do("POST", notes+"/delete", map[string]any{"folder_ids": []any{dest}}), http.StatusNoContent)
	expect(t, "удалена вложенная", a.do("GET", firstPath, nil), http.StatusNotFound)
	remaining := a.do("GET", notes+"?folder_id=0", nil).list
	if len(a.do("GET", folders, nil).list) != 0 || len(remaining) != 1 || remaining[0].(map[string]any)["id"] != secondID {
		t.Fatal("нарушение структуры после удаления")
	}
}

func TestNoteFoldersConcurrentMoves(t *testing.T) {
	a, login := register(t)
	b := newClient(t)
	expect(t, "вторая сессия", b.do("POST", "/login", map[string]string{
		"login": login, "password": "secret123",
	}), http.StatusOK)
	const path = "/me/note-folders"
	left := a.do("POST", path, map[string]string{"name": "A"}).body["id"]
	right := b.do("POST", path, map[string]string{"name": "B"}).body["id"]
	var first, second int
	t.Run("встречные переносы", func(t *testing.T) {
		t.Run("A в B", func(t *testing.T) {
			t.Parallel()
			c := &client{t: t, session: a.session}
			first = c.do("POST", "/me/notes/move", map[string]any{
				"folder_ids": []any{left}, "folder_id": right,
			}).status
		})
		t.Run("B в A", func(t *testing.T) {
			t.Parallel()
			c := &client{t: t, session: b.session}
			second = c.do("POST", "/me/notes/move", map[string]any{
				"folder_ids": []any{right}, "folder_id": left,
			}).status
		})
	})
	if min(first, second) != http.StatusNoContent || max(first, second) != http.StatusBadRequest {
		t.Fatalf("должен пройти ровно один перенос, ответы %d и %d", first, second)
	}
}
