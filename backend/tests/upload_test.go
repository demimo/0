package tests

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestUploadTicket(t *testing.T) {
	a, _ := register(t)
	b, _ := register(t)
	const path = "/me/uploads"
	request := map[string]any{"name": "тест.bin", "type": "application/octet-stream", "size": 3}
	expect(t, "без входа", newClient(t).do("POST", path, request), http.StatusUnauthorized)
	ticket := a.do("POST", path, request)
	expect(t, "заявка", ticket, http.StatusCreated)
	location := ticket.body["url"].(string)
	u, err := url.Parse(location)
	if err != nil || !strings.Contains(u.Query().Get("X-Amz-SignedHeaders"), "content-length") ||
		!strings.Contains(u.Query().Get("X-Amz-SignedHeaders"), "content-type") || ticket.body["expires_at"] == nil {
		t.Fatal("ссылка должна ограничивать размер, тип и срок загрузки")
	}
	body := map[string]any{"upload_id": ticket.body["upload_id"]}
	const attach = "/me/notes/upload"
	expect(t, "до PUT", a.do("POST", attach, body), http.StatusBadRequest)
	data := []byte{1, 2, 3}
	putObject(t, location, "application/octet-stream", data)
	expect(t, "чужая заявка", b.do("POST", attach, body), http.StatusNotFound)
	expect(t, "отказ в доступе не расходует заявку", a.do("POST", "/companies/999999999/messages", body), http.StatusForbidden)
	note := a.do("POST", attach, body)
	expect(t, "подтверждение", note, http.StatusCreated)
	expect(t, "повторное подтверждение", a.do("POST", attach, body), http.StatusNotFound)
	putObject(t, location, "application/octet-stream", []byte{4, 5, 6})
	filePath := fmt.Sprintf("/me/notes/%.0f/file", note.body["id"])
	res := a.do("GET", filePath, nil)
	expect(t, "ссылка", res, http.StatusOK)
	signed, err := url.Parse(res.body["url"].(string))
	if err != nil || signed.Path == u.Path || !signed.Query().Has("X-Amz-Signature") {
		t.Fatal("нужна подписанная ссылка на отдельный объект")
	}
	code, _, actual := a.readObject(signed.String())
	if code != 200 || !bytes.Equal(actual, data) {
		t.Fatal("повторный PUT затронул уже сохранённый файл")
	}
	if a.do("GET", "/me/storage", nil).body["used"] != float64(len(data)) {
		t.Fatal("неверный расход квоты")
	}
}

func TestUploadValidation(t *testing.T) {
	c, _ := register(t)
	maxMB, _ := strconv.Atoi(envValue("MAX_UPLOAD_MB"))
	for _, tc := range []struct {
		name   string
		typ    string
		size   any
		status int
	}{
		{"a.bin", "application/octet-stream", nil, 400},
		{"a.bin", "application/octet-stream", -1, 400},
		{"../a.bin", "application/octet-stream", 1, 400},
		{"test", "text/plain\r\n", 1, 400},
		{"test", "text/plain", (int64(maxMB) << 20) + 1, 413},
	} {
		res := c.do("POST", "/me/uploads", map[string]any{"name": tc.name, "type": tc.typ, "size": tc.size})
		expect(t, "некорректная заявка", res, tc.status)
	}
}

func TestDirectAttachmentAfterAccountDeletion(t *testing.T) {
	sender, _ := register(t)
	recipient, _ := register(t)
	senderID := profileID(sender)
	res := sender.sendFile(fmt.Sprintf("/profiles/%d/messages", profileID(recipient)), "", "a.txt", "text/plain", []byte("текст"))
	expect(t, "личное вложение", res, http.StatusCreated)
	path := fmt.Sprintf("/profiles/%d/messages/%.0f/file", senderID, res.body["id"])
	expect(t, "удаление отправителя", sender.do("DELETE", "/me", nil), http.StatusNoContent)
	code, _, content := recipient.download(path)
	if code != 200 || string(content) != "текст" {
		t.Fatal("после удаления отправителя вложение должно остаться у получателя")
	}
	expect(t, "удаление получателя", recipient.do("DELETE", "/me", nil), http.StatusNoContent)
}
