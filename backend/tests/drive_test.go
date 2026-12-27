package tests

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
)

func TestDriveObjects(t *testing.T) {
	a, _ := register(t)
	b, _ := register(t)
	profile := a.do("GET", "/me/profile", nil).body["id"]
	prefix := fmt.Sprintf("drive/%.0f/", profile)
	storage := storageClient(t)
	bucket := envValue("S3_BUCKET")
	keys := func() []string {
		t.Helper()
		var list []string
		for obj := range storage.ListObjects(t.Context(), bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
			if obj.Err != nil {
				t.Fatal(obj.Err)
			}
			list = append(list, obj.Key)
		}
		return list
	}
	checkObject := func(folder, filename, want string) {
		t.Helper()
		for _, key := range keys() {
			if !strings.Contains(key, folder) || !strings.HasSuffix(key, "-"+filename) {
				continue
			}
			obj, err := storage.GetObject(t.Context(), bucket, key, minio.GetObjectOptions{})
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(obj)
			obj.Close()
			if err != nil {
				t.Fatal(err)
			}
			if string(data) == want {
				return
			}
		}
		t.Fatalf("не нашли %s в %s с ожидаемым содержимым: %v", filename, folder, keys())
	}

	const base = "/me/notes"
	const folders = "/me/note-folders"
	folder := a.do("POST", folders, map[string]string{"name": "План на май"})
	expect(t, "создание папки", folder, http.StatusCreated)
	if list := keys(); len(list) != 1 || !strings.Contains(list[0], "-План на май/") {
		t.Fatalf("пустая папка: %v", list)
	}
	dir := folder.body["id"]
	dirPath := fmt.Sprintf("%s/%.0f", folders, dir)
	const text = "раз два\r\n\t📝  "
	created := a.do("POST", base, map[string]any{"folder_id": dir, "content": text})
	expect(t, "создание", created, http.StatusCreated)
	if created.body["editable"] != true || created.body["filename"] != "Untitled-1.txt" ||
		created.body["file_size"] != float64(len(text)) || created.body["file_id"] != nil {
		t.Fatalf("метаданные: %v", created.body)
	}
	checkObject("-План на май/", "Untitled-1.txt", text)
	id := created.body["id"]
	path := fmt.Sprintf("%s/%.0f", base, id)
	code, typ, data := a.download(path + "/file")
	if code != 200 || typ != "text/plain; charset=utf-8" || string(data) != text {
		t.Fatal(code, typ, string(data))
	}
	if code, _, _ := b.download(path + "/file"); code != 404 {
		t.Fatal("чужой файл", code)
	}

	expect(t, "не путь", a.do("PUT", path, map[string]string{"title": "../x"}), 400)
	expect(t, "переименование", a.do("PUT", path, map[string]string{"title": "Смета.txt"}), 200)
	expect(t, "переименование родителя", a.do("PUT", dirPath, map[string]string{"name": "Июнь"}), 204)
	checkObject("-Июнь/", "Смета.txt", text)
	query := base + "?q=" + url.QueryEscape("смета.txt")
	if len(a.do("GET", query, nil).list) != 1 || len(b.do("GET", query, nil).list) != 0 {
		t.Fatal("поиск не ограничен профилем или не видит вложенный файл")
	}

	selection := map[string]any{"note_ids": []any{id}}
	copied := a.do("POST", base+"/copy?return_ids=1", selection)
	expect(t, "копия в корень", copied, 200)
	copyID := copied.body["note_ids"].([]any)[0]
	copyPath := fmt.Sprintf("%s/%.0f", base, copyID)
	expect(t, "сохранение", a.do("PUT", path, map[string]string{"content": "новый текст"}), 200)
	if a.do("GET", copyPath, nil).body["content"] != text {
		t.Fatal("копия изменилась")
	}
	if used := a.do("GET", "/me/storage", nil).body["used"]; used != float64(len(text)+len("новый текст")) {
		t.Fatal("квота после сохранения", used)
	}
	tree := map[string]any{"folder_ids": []any{dir}}
	expect(t, "корзина", a.do("POST", base+"/delete", tree), 204)
	checkObject("/trash/", "Смета.txt", "новый текст")
	expect(t, "восстановление", a.do("POST", base+"/restore", tree), 200)
	checkObject("/files/", "Смета.txt", "новый текст")
	expect(t, "снова в корзину", a.do("POST", base+"/delete", tree), 204)
	expect(t, "очистка", a.do("POST", base+"/purge", tree), 204)
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	for deadline := time.Now().Add(3*interval + 5*time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if list := keys(); len(list) == 1 {
			checkObject("/files/", "Смета.txt", text)
			return
		}
	}
	t.Fatalf("остались старые объекты: %v", keys())
}

func TestDriveQuotaRollback(t *testing.T) {
	a, _ := register(t)
	quota := int(a.do("GET", "/me/storage", nil).body["quota"].(float64))
	const text = "первая версия"
	n := a.do("POST", "/me/notes", map[string]string{"content": text})
	expect(t, "заметка", n, http.StatusCreated)
	path := fmt.Sprintf("/me/notes/%.0f", n.body["id"])
	fill := bytes.Repeat([]byte{1}, quota-len(text))
	expect(t, "занять остаток", a.sendFile("/me/notes/upload", "", "fill.bin", "application/octet-stream", fill), http.StatusCreated)
	expect(t, "сверх квоты", a.do("PUT", path, map[string]string{"content": text + "!"}), http.StatusRequestEntityTooLarge)
	expect(t, "копия сверх квоты", a.do("POST", "/me/notes/copy", map[string]any{"note_ids": []any{n.body["id"]}}), http.StatusRequestEntityTooLarge)
	if a.do("GET", path, nil).body["content"] != text || len(a.do("GET", "/me/notes", nil).list) != 2 {
		t.Fatal("неуспешная запись затронула исходный текст или оставила копию")
	}
	expect(t, "уменьшение при полной квоте", a.do("PUT", path, map[string]string{"content": "x"}), http.StatusOK)
	if used := a.do("GET", "/me/storage", nil).body["used"]; used != float64(len(fill)+1) {
		t.Fatal("не обновился размер", used)
	}
}

func TestDriveTextUpload(t *testing.T) {
	a, _ := register(t)
	const text = "Первая строка\nВторая"
	res := a.sendFile("/me/notes/upload", "", "hello.txt", "text/plain", []byte(text))
	expect(t, "импорт текста", res, 201)
	if res.body["content"] != text || res.body["editable"] != true {
		t.Fatal(res.body)
	}
	path := fmt.Sprintf("/me/notes/%.0f", res.body["id"])
	change := map[string]any{"content": "обновлено", "if_updated_at": res.body["updated_at"]}
	expect(t, "изменить текст", a.do("PUT", path, change), 200)
	change["content"] = "запоздалое сохранение"
	expect(t, "устаревшее изменение", a.do("PUT", path, change), http.StatusConflict)
	if code, _, data := a.download(path + "/file"); code != 200 || string(data) != "обновлено" {
		t.Fatal("неверное скачивание", code, string(data))
	}
	res = a.sendFile("/me/notes/upload", "", "binary.txt", "text/plain", []byte{0xff, 0x00})
	expect(t, "двоичный файл", res, 201)
	if res.body["editable"] != false {
		t.Fatal("не-UTF8 открыт для изменения")
	}
}
