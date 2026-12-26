package tests

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Сколько файлов лежит в S3-хранилище.
// Через API этого не видно, поэтому тест заглядывает в хранилище напрямую.
func storedFiles(t *testing.T) int {
	t.Helper()

	// в .env адрес хранилища — для контейнера (s3:9000); снаружи тот же порт на 127.0.0.1
	endpoint := envValue("S3_ENDPOINT")
	_, port, _ := strings.Cut(endpoint, ":")
	client, err := minio.New("127.0.0.1:"+port, &minio.Options{
		Creds: credentials.NewStaticV4(envValue("S3_ACCESS_KEY"), envValue("S3_SECRET_KEY"), ""),
	})
	if err != nil {
		t.Fatal(err)
	}

	// считаем файлы в бакете
	count := 0
	for object := range client.ListObjects(context.Background(), envValue("S3_BUCKET"), minio.ListObjectsOptions{}) {
		if object.Err != nil {
			t.Fatal(object.Err)
		}
		count++
	}
	return count
}

func TestDeleteCompanyRemovesFiles(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)

	// по файлу в чат компании и в её задачу
	chat := fmt.Sprintf("/companies/%d/messages", companyID)
	expect(t, "файл в чат", owner.sendFile(chat, "", "a.txt", "text/plain", []byte("a")), http.StatusCreated)
	task := fmt.Sprintf("/company-tasks/%d/messages", taskID)
	expect(t, "файл в задачу", worker.sendFile(task, "", "b.txt", "text/plain", []byte("b")), http.StatusCreated)

	// удаляем компанию — оба файла должна убрать из хранилища фоновая чистка
	before := storedFiles(t)
	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)

	// ждём чистку: файл удаляется не раньше, чем через два интервала CLEANUP_INTERVAL
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	deadline := time.Now().Add(3*interval + 5*time.Second)
	after := storedFiles(t)
	for before-after < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Second)
		after = storedFiles(t)
	}
	if before-after < 2 {
		t.Fatalf("в хранилище было %d файлов, стало %d, ожидали на 2 меньше", before, after)
	}
}

// Отправляет сообщение с файлом формой multipart/form-data.
func (c *client) sendFile(path, text, fileName, contentType string, content []byte) response {
	c.t.Helper()
	return c.upload("POST", path, text, fileName, contentType, content)
}

// Отправляет форму multipart/form-data с полями text и file указанным методом.
func (c *client) upload(method, path, text, fileName, contentType string, content []byte) response {
	c.t.Helper()

	// собираем форму: поле text и поле file
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("text", text)

	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, fileName))
	header.Set("Content-Type", contentType)
	part, _ := form.CreatePart(header)
	part.Write(content)
	form.Close()

	// отправляем с кукой сессии
	req, _ := http.NewRequest(method, baseURL()+path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	return c.send(req)
}

// Скачивает файл: код ответа, тип и содержимое.
func (c *client) download(path string) (int, string, []byte) {
	c.t.Helper()

	req, _ := http.NewRequest("GET", baseURL()+path, nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()

	content, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), content
}

func TestCompanyChatFile(t *testing.T) {
	owner, companyID, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	messages := fmt.Sprintf("/companies/%d/messages", companyID)
	picture := []byte("\x89PNG картинка")

	// отправляем картинку без текста — так можно
	sent := owner.sendFile(messages, "", "фото.png", "image/png", picture)
	expect(t, "отправка файла", sent, http.StatusCreated)
	if sent.body["file_name"] != "фото.png" || sent.body["file_type"] != "image/png" {
		t.Fatalf("описание файла %v", sent.body)
	}
	if _, ok := sent.body["file_key"]; ok {
		t.Fatal("ключ файла в хранилище попал в ответ")
	}
	filePath := fmt.Sprintf("%s/%d/file", messages, int64(sent.body["id"].(float64)))

	// участник скачивает тот же файл
	status, contentType, content := user.download(filePath)
	if status != http.StatusOK || contentType != "image/png" || !bytes.Equal(content, picture) {
		t.Fatalf("скачивание: код %d, тип %s, %d байт", status, contentType, len(content))
	}

	// посторонний скачать не может
	stranger, _ := register(t)
	status, _, _ = stranger.download(filePath)
	if status != http.StatusForbidden {
		t.Fatalf("посторонний: код %d, ожидали 403", status)
	}

	// у сообщения без файла скачивать нечего
	text := owner.do("POST", messages, map[string]string{"text": "просто текст"})
	status, _, _ = owner.download(fmt.Sprintf("%s/%d/file", messages, int64(text.body["id"].(float64))))
	if status != http.StatusNotFound {
		t.Fatalf("сообщение без файла: код %d, ожидали 404", status)
	}

	// пустое сообщение без файла по-прежнему нельзя
	expect(t, "пустая форма", owner.sendFile(messages, "", "", "", nil), http.StatusBadRequest)
}

func TestTaskChatFile(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	messages := fmt.Sprintf("/company-tasks/%d/messages", taskID)

	// документ с текстом в задаче компании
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

	// после удаления задачи файла нет
	expect(t, "удаление задачи", owner.do("DELETE", fmt.Sprintf("/company-tasks/%d", taskID), nil), http.StatusNoContent)
	status, _, _ = owner.download(filePath)
	if status != http.StatusNotFound {
		t.Fatalf("после удаления: код %d, ожидали 404", status)
	}
}

// После повторного чтения описания вложений и превью берутся из модуля file.
func TestFileMetadataInMessagesAndChats(t *testing.T) {
	_, _, author, me, companyID := taskSetup(t)
	taskID := createTask(t, author, me, companyID)
	personal := me.do("POST", "/me/tasks", map[string]string{"title": "Мои файлы"})
	expect(t, "личная задача", personal, http.StatusCreated)
	personalID := int64(personal.body["id"].(float64))

	paths := map[string]string{
		"company":       fmt.Sprintf("/companies/%d/messages", companyID),
		"company_task":  fmt.Sprintf("/company-tasks/%d/messages", taskID),
		"personal_task": fmt.Sprintf("/personal-tasks/%d/messages", personalID),
		"direct":        fmt.Sprintf("/profiles/%d/messages", profileID(author)),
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
