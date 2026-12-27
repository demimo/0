package tests

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestNoteTrash(t *testing.T) {
	a, _ := register(t)
	b, _ := register(t)
	const base = "/me/notes"
	const dirs = "/me/note-folders"
	create := func(name string, parent any) any {
		res := a.do("POST", dirs, map[string]any{"name": name, "parent_id": parent})
		expect(t, "создание папки", res, http.StatusCreated)
		return res.body["id"]
	}
	root := create("Проект", nil)
	child := create("Май", root)
	first := a.do("POST", base, map[string]any{"folder_id": child, "content": "текст"}).body["id"]
	second := a.do("POST", base, map[string]any{"folder_id": child}).body["id"]
	path := func(id any) string { return fmt.Sprintf("%s/%.0f", base, id) }
	folder := map[string]any{"folder_ids": []any{root}}
	item := map[string]any{"note_ids": []any{second}}

	expect(t, "без авторизации", newClient(t).do("GET", base+"/trash", nil), http.StatusUnauthorized)
	expect(t, "активную папку нельзя очистить", a.do("POST", base+"/purge", folder), http.StatusNotFound)
	expect(t, "отдельное удаление", a.do("DELETE", path(second), nil), http.StatusNoContent)
	expect(t, "удаление дерева", a.do("POST", base+"/delete", map[string]any{
		"note_ids": []any{first}, "folder_ids": []any{root, child},
	}), http.StatusNoContent)
	if len(a.do("GET", base+"/trash", nil).list) != 2 || len(b.do("GET", base+"/trash", nil).list) != 0 {
		t.Fatal("в корзине должны быть только отдельно удалённые элементы владельца")
	}
	expect(t, "изменить вложенную", a.do("PUT", path(first), map[string]string{"title": "x"}), http.StatusNotFound)
	expect(t, "создание внутри удалённой папки", a.do("POST", base, map[string]any{"folder_id": child}), http.StatusNotFound)
	expect(t, "создание подпапки в корзине", a.do("POST", dirs, map[string]any{"name": "x", "parent_id": child}), http.StatusNotFound)
	expect(t, "чужое восстановление", b.do("POST", base+"/restore", folder), http.StatusNotFound)
	expect(t, "чужое удаление", b.do("POST", base+"/purge", item), http.StatusNotFound)
	expect(t, "нельзя очистить часть дерева", a.do("POST", base+"/purge", map[string]any{"note_ids": []any{first}}), http.StatusNotFound)
	create("Проект", nil)
	res := a.do("POST", base+"/restore", folder)
	expect(t, "восстановление", res, http.StatusOK)
	if len(res.body["folders"].([]any)) != 3 {
		t.Fatalf("не все папки восстановлены: %v", res.body)
	}
	saved := a.do("GET", path(first), nil)
	if saved.body["content"] != "текст" || saved.body["folder_id"] != child {
		t.Fatalf("потерян текст или связь: %v", saved.body)
	}
	expect(t, "отдельная запись остаётся в корзине", a.do("GET", path(second), nil), http.StatusNotFound)
	expect(t, "повторное удаление", a.do("POST", base+"/delete", folder), http.StatusNoContent)
	expect(t, "очистка", a.do("POST", base+"/purge", folder), http.StatusNoContent)
	expect(t, "восстановление после очистки", a.do("POST", base+"/restore", folder), http.StatusNotFound)
	expect(t, "восстановление в корень", a.do("POST", base+"/restore", item), http.StatusOK)
	if got := a.do("GET", path(second), nil); got.status != http.StatusOK || got.body["folder_id"] != nil {
		t.Fatal(got)
	}
}

func TestNoteFiles(t *testing.T) {
	a, _ := register(t)
	b, _ := register(t)
	const base = "/me/notes"
	dir := a.do("POST", "/me/note-folders", map[string]string{"name": "Фото"}).body["id"]
	upload := fmt.Sprintf("%s/upload?folder_id=%.0f", base, dir)
	data := []byte{0, 1, 2, 255, 0, 3}
	expect(t, "нет файла", a.sendFile(upload, "", "", "", nil), http.StatusBadRequest)
	expect(t, "чужая папка", b.sendFile(upload, "", "test.png", "image/png", data), http.StatusNotFound)
	if b.do("GET", "/me/storage", nil).body["used"] != float64(0) {
		t.Fatal("ошибка загрузки заняла место")
	}
	res := a.sendFile(upload, "", "фото.png", "image/png", data)
	expect(t, "загрузка", res, http.StatusCreated)
	if res.body["title"] != "фото.png" || res.body["file_size"] != float64(len(data)) || res.body["file_type"] != "image/png" || res.body["folder_id"] != dir || res.body["file_id"] != nil {
		t.Fatalf("метаданные: %v", res.body)
	}
	id := res.body["id"]
	path := fmt.Sprintf("%s/%.0f", base, id)
	file := path + "/file"
	check := func(c *client, path string, status int) {
		t.Helper()
		code, typ, content := c.download(path)
		if code != status || (status == http.StatusOK && (typ != "image/png" || !bytes.Equal(content, data))) {
			t.Fatalf("скачивание %s: %d %s %v", path, code, typ, content)
		}
	}
	check(b, file, http.StatusNotFound)
	check(a, file, http.StatusOK)
	expect(t, "нулевой размер", a.sendFile(base+"/upload", "", "empty.txt", "text/plain", nil), http.StatusCreated)
	expect(t, "текстовые изменения файла запрещены", a.do("PUT", path, map[string]string{"content": "x"}), http.StatusBadRequest)
	expect(t, "переименование", a.do("PUT", path, map[string]string{"title": "май.png"}), http.StatusOK)
	list := a.do("GET", base, nil).list
	if len(list) != 2 || list[0].(map[string]any)["file_size"] != float64(0) || list[1].(map[string]any)["title"] != "май.png" || list[1].(map[string]any)["file_size"] != float64(len(data)) {
		t.Fatal(list)
	}

	selection := map[string]any{"note_ids": []any{id}}
	copy := a.do("POST", base+"/copy?return_ids=1", selection)
	expect(t, "копия", copy, http.StatusOK)
	other := copy.body["note_ids"].([]any)[0]
	copyPath := fmt.Sprintf("%s/%.0f/file", base, other)
	if a.do("GET", "/me/storage", nil).body["used"] != float64(len(data)) {
		t.Fatal("копирование удвоило расход квоты")
	}
	expect(t, "в корзину", a.do("DELETE", path, nil), http.StatusNoContent)
	check(a, file, http.StatusNotFound)
	expect(t, "очистка оригинала", a.do("POST", base+"/purge", selection), http.StatusNoContent)
	check(a, copyPath, http.StatusOK)

	copySelection := map[string]any{"note_ids": []any{other}}
	expect(t, "копия в корзине", a.do("POST", base+"/delete", copySelection), http.StatusNoContent)
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	time.Sleep(2*interval + time.Second)
	expect(t, "восстановление копии", a.do("POST", base+"/restore", copySelection), http.StatusOK)
	check(a, copyPath, http.StatusOK)
	expect(t, "повторно в корзину", a.do("POST", base+"/delete", copySelection), http.StatusNoContent)
	expect(t, "удаление последней ссылки", a.do("POST", base+"/purge", copySelection), http.StatusNoContent)
	for deadline := time.Now().Add(2*interval + 5*time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if a.do("GET", "/me/storage", nil).body["used"] == float64(0) {
			return
		}
	}
	t.Fatal("место не освободилось")
}

func TestNoteMoveGroups(t *testing.T) {
	a, _ := register(t)
	const base = "/me/notes"
	folder := a.do("POST", "/me/note-folders", map[string]string{"name": "Разное"}).body["id"]
	left := a.do("POST", base, map[string]any{}).body["id"]
	right := a.do("POST", base, map[string]any{"folder_id": folder}).body["id"]
	groups := []map[string]any{
		{"note_ids": []any{left}, "folder_id": folder},
		{"note_ids": []any{right}, "folder_id": 999999999},
	}
	move := func() response { return a.do("POST", base+"/move", map[string]any{"groups": groups}) }
	expect(t, "ошибка второй группы", move(), http.StatusNotFound)
	if a.do("GET", fmt.Sprintf("%s/%.0f", base, left), nil).body["folder_id"] != nil {
		t.Fatal("откат первой группы не выполнен")
	}
	groups[1]["folder_id"] = nil
	expect(t, "перенос в разные папки", move(), http.StatusNoContent)
	for id, expected := range map[any]any{left: folder, right: nil} {
		if a.do("GET", fmt.Sprintf("%s/%.0f", base, id), nil).body["folder_id"] != expected {
			t.Fatal("неверная папка")
		}
	}
}
