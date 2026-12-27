package tests

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func storageClient(t *testing.T) *minio.Client {
	t.Helper()

	endpoint := envValue("S3_ENDPOINT")
	_, port, _ := strings.Cut(endpoint, ":")
	client, err := minio.New("127.0.0.1:"+port, &minio.Options{
		Creds: credentials.NewStaticV4(envValue("S3_ACCESS_KEY"), envValue("S3_SECRET_KEY"), ""),
	})
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestDeleteCompanyRemovesFiles(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	upload := func(c *client, path string) string {
		t.Helper()
		sent := c.sendFile(path, "", "a.txt", "text/plain", []byte("a"))
		expect(t, "вложение", sent, http.StatusCreated)
		ticket := c.do("GET", fmt.Sprintf("%s/%.0f/file", path, sent.body["id"]), nil)
		expect(t, "ссылка", ticket, http.StatusOK)
		return ticket.body["url"].(string)
	}
	chatURL := upload(owner, fmt.Sprintf("/companies/%d/messages", companyID))
	taskURL := upload(worker, fmt.Sprintf("/company-tasks/%d/messages", taskID))

	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)
	for _, c := range []*client{owner, worker} {
		if used := c.do("GET", "/me/storage", nil).body["used"]; used != float64(0) {
			t.Fatalf("не освободилась квота автора вложения: %v", used)
		}
	}

	// Проверяем конкретные объекты, чтобы удаление временных загрузок
	// или вложений из других тестов не влияло на результат.
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	deadline := time.Now().Add(3*interval + 5*time.Second)
	for time.Now().Before(deadline) {
		chat, _, _ := owner.readObject(chatURL)
		task, _, _ := worker.readObject(taskURL)
		if chat == http.StatusNotFound && task == http.StatusNotFound {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("в хранилище остались вложения компании или задачи")
}

func (c *client) sendFile(path, text, fileName, contentType string, content []byte) response {
	c.t.Helper()
	return c.upload("POST", path, text, fileName, contentType, content)
}

func (c *client) stage(fileName, contentType string, content []byte) response {
	c.t.Helper()
	res := c.do("POST", "/me/uploads", map[string]any{"name": fileName, "type": contentType, "size": len(content)})
	if res.status == http.StatusCreated {
		putObject(c.t, res.body["url"].(string), contentType, content)
	}
	return res
}

func putObject(t *testing.T, location, contentType string, content []byte) {
	t.Helper()
	req, err := http.NewRequest("PUT", location, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if !req.URL.Query().Has("X-Amz-Signature") || strings.HasPrefix(location, baseURL()+"/") {
		t.Fatal("ожидалась прямая подписанная ссылка S3")
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("загрузка в S3: %s", resp.Status)
	}
}

const textType = "text/plain; charset=utf-8"

func (c *client) noteText(text string) map[string]any {
	c.t.Helper()
	res := c.stage("note.txt", textType, []byte(text))
	expect(c.t, "подготовка текста", res, http.StatusCreated)
	return map[string]any{"upload_id": res.body["upload_id"], "preview": preview(text)}
}

func preview(text string) string {
	runes := []rune(text)
	return string(runes[:min(100, len(runes))])
}

func (c *client) createText(text string, folder any) response {
	c.t.Helper()
	body := c.noteText(text)
	body["folder_id"] = folder
	return c.do("POST", "/me/notes", body)
}

func (c *client) upload(method, path, text, fileName, contentType string, content []byte) response {
	c.t.Helper()
	u, err := url.Parse(path)
	if err != nil {
		c.t.Fatal(err)
	}
	body := map[string]any{}
	if u.Path == "/me/notes/upload" {
		if folder := u.Query().Get("folder_id"); folder != "" {
			body["folder_id"], err = strconv.ParseInt(folder, 10, 64)
			if err != nil {
				c.t.Fatal(err)
			}
		}
		if strings.HasSuffix(strings.ToLower(fileName), ".txt") && len(content) <= 1<<20 && utf8.Valid(content) && !bytes.Contains(content, []byte{0}) {
			contentType = textType
			body["preview"] = preview(string(content))
		}
	} else if text != "" {
		body["text"] = text
	}
	ticket := c.stage(fileName, contentType, content)
	if ticket.status != http.StatusCreated {
		return ticket
	}
	body["upload_id"] = ticket.body["upload_id"]
	return c.do(method, u.Path, body)
}

func (c *client) download(path string) (int, string, []byte) {
	c.t.Helper()
	ticket := c.do("GET", path, nil)
	if ticket.status != http.StatusOK {
		return ticket.status, "", nil
	}
	return c.readObject(ticket.body["url"].(string))
}

func (c *client) readText(note response) string {
	c.t.Helper()
	expect(c.t, "метаданные заметки", note, http.StatusOK)
	if _, ok := note.body["content"]; ok {
		c.t.Fatal("текст не должен передаваться через API")
	}
	code, _, data := c.readObject(note.body["download_url"].(string))
	if code != http.StatusOK {
		c.t.Fatalf("чтение заметки: %d", code)
	}
	return string(data)
}

func (c *client) readObject(location string) (int, string, []byte) {
	c.t.Helper()
	resp, err := http.Get(location)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), content
}

func TestCompanyChatFile(t *testing.T) {
	owner, companyID, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	messages := fmt.Sprintf("/companies/%d/messages", companyID)
	picture := []byte("\x89PNG картинка")

	sent := owner.sendFile(messages, "", "фото.png", "image/png", picture)
	expect(t, "отправка файла", sent, http.StatusCreated)
	if sent.body["file_name"] != "фото.png" || sent.body["file_type"] != "image/png" {
		t.Fatalf("описание файла %v", sent.body)
	}
	if _, ok := sent.body["file_key"]; ok {
		t.Fatal("ключ файла в хранилище попал в ответ")
	}
	filePath := fmt.Sprintf("%s/%d/file", messages, int64(sent.body["id"].(float64)))

	status, contentType, content := user.download(filePath)
	if status != http.StatusOK || contentType != "image/png" || !bytes.Equal(content, picture) {
		t.Fatalf("скачивание: код %d, тип %s, %d байт", status, contentType, len(content))
	}

	stranger, _ := register(t)
	status, _, _ = stranger.download(filePath)
	if status != http.StatusForbidden {
		t.Fatalf("посторонний: код %d, ожидали 403", status)
	}

	text := owner.do("POST", messages, map[string]string{"text": "просто текст"})
	status, _, _ = owner.download(fmt.Sprintf("%s/%d/file", messages, int64(text.body["id"].(float64))))
	if status != http.StatusNotFound {
		t.Fatalf("сообщение без файла: код %d, ожидали 404", status)
	}

	expect(t, "пустая форма", owner.sendFile(messages, "", "", "", nil), http.StatusBadRequest)
}

func TestTaskChatFile(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	messages := fmt.Sprintf("/company-tasks/%d/messages", taskID)

	sent := worker.sendFile(messages, "отчёт готов", "отчёт.pdf", "application/pdf", []byte("%PDF"))
	expect(t, "отправка", sent, http.StatusCreated)
	if sent.body["text"] != "отчёт готов" {
		t.Fatalf("текст %v", sent.body["text"])
	}
	filePath := fmt.Sprintf("%s/%d/file", messages, int64(sent.body["id"].(float64)))

	status, _, _ := owner.download(filePath)
	if status != http.StatusOK {
		t.Fatalf("владелец скачивает: код %d", status)
	}

	expect(t, "удаление задачи", owner.do("DELETE", fmt.Sprintf("/company-tasks/%d", taskID), nil), http.StatusNoContent)
	status, _, _ = owner.download(filePath)
	if status != http.StatusNotFound {
		t.Fatalf("после удаления: код %d, ожидали 404", status)
	}
}

func TestFileMetadataInMessagesAndChats(t *testing.T) {
	_, _, author, me, companyID := taskSetup(t)
	taskID := createTask(t, author, me, companyID)

	paths := map[string]string{
		"company":      fmt.Sprintf("/companies/%d/messages", companyID),
		"company_task": fmt.Sprintf("/company-tasks/%d/messages", taskID),
		"direct":       fmt.Sprintf("/profiles/%d/messages", profileID(author)),
	}
	for kind, path := range paths {
		expect(t, kind, me.sendFile(path, "начало", "первый.txt", "text/plain", []byte("abc")), http.StatusCreated)
		expect(t, kind, me.do("POST", path, map[string]string{"text": "без файла"}), http.StatusCreated)
		sent := me.sendFile(path, "", kind+".pdf", "application/pdf", []byte(kind))
		expect(t, kind, sent, http.StatusCreated)

		messages := me.do("GET", path, nil)
		expect(t, kind, messages, http.StatusOK)
		if len(messages.list) != 3 {
			t.Fatalf("%s: сообщения %v", kind, messages.list)
		}
		first := messages.list[0].(map[string]any)
		plain := messages.list[1].(map[string]any)
		last := messages.list[2].(map[string]any)
		if first["file_name"] != "первый.txt" || first["file_type"] != "text/plain" || first["file_size"] != float64(3) {
			t.Fatalf("%s: первое вложение %v", kind, first)
		}
		for _, field := range []string{"file_name", "file_type", "file_size"} {
			if _, ok := plain[field]; ok {
				t.Fatalf("%s: поле %s у сообщения без файла", kind, field)
			}
		}
		for _, m := range []map[string]any{sent.body, last} {
			if m["file_name"] != kind+".pdf" || m["file_type"] != "application/pdf" || m["file_size"] != float64(len(kind)) {
				t.Fatalf("%s: последнее вложение %v", kind, m)
			}
			for _, field := range []string{"file_id", "file_key", "key"} {
				if _, ok := m[field]; ok {
					t.Fatalf("%s: внутреннее поле %s в ответе", kind, field)
				}
			}
		}
	}

	chats := me.do("GET", "/me/chats", nil)
	expect(t, "переписки", chats, http.StatusOK)
	for _, item := range chats.list {
		c := chat(item)
		kind := c["kind"].(string)
		if _, ok := paths[kind]; !ok || c["last_file_name"] != kind+".pdf" || c["last_file_id"] != nil {
			t.Fatalf("последнее вложение в переписке: %v", c)
		}
		delete(paths, kind)
	}
	if len(paths) > 0 {
		t.Fatalf("не показаны переписки: %v", paths)
	}
}
