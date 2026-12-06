package handler

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"backend/internal/chat/service"
	"backend/internal/platform"
	"backend/internal/platform/files"
)

// ChatHandler — все HTTP-обработчики модуля chat.
// Сообщения задач компании — в company_task_message.go, личных задач —
// в personal_task_message.go, общего чата компании — в company_message.go.
//
// Сообщение отправляется одним из двух способов:
//   - JSON {"text": "..."} — только текст;
//   - форма multipart/form-data: поле text (можно пустое) и поле file — сообщение с файлом.
type ChatHandler struct {
	chatService *service.ChatService
}

func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// Читает параметры списка сообщений из запроса:
//   - ?after_id=ID — только новые после ID (так экран догружает пришедшие);
//   - ?before_id=ID — последние до ID (так подгружаются старые); без обоих — самые последние;
//   - ?q=текст — только сообщения с этим текстом;
//   - ?limit=N — сколько отдать, не больше PAGE_SIZE.
//
// Возвращает false, если ответ с ошибкой уже отправлен.
func readListParams(w http.ResponseWriter, r *http.Request) (afterID, beforeID int64, q string, limit int, ok bool) {
	afterID, err := platform.QueryID(r, "after_id")
	if err != nil {
		platform.BadRequest(w, "неверный after_id")
		return 0, 0, "", 0, false
	}

	beforeID, err = platform.QueryID(r, "before_id")
	if err != nil {
		platform.BadRequest(w, "неверный before_id")
		return 0, 0, "", 0, false
	}

	limit, err = platform.Limit(r)
	if err != nil {
		platform.BadRequest(w, "неверный limit")
		return 0, 0, "", 0, false
	}

	q = strings.TrimSpace(r.URL.Query().Get("q"))
	return afterID, beforeID, q, limit, true
}

// Читает текст и файл сообщения: из JSON или из формы с файлом.
// Файла нет — file равен nil. Пустое сообщение без файла — 400.
// Возвращает false, если ответ с ошибкой уже отправлен.
func readMessage(w http.ResponseWriter, r *http.Request) (string, *files.Upload, bool) {
	// пришёл JSON — только текст
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		var req struct {
			Text string `json:"text"`
		}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			platform.BadRequest(w, "неверный JSON")
			return "", nil, false
		}

		// пустое сообщение не отправляем
		text := strings.TrimSpace(req.Text)
		if text == "" {
			platform.BadRequest(w, "сообщение не может быть пустым")
			return "", nil, false
		}

		return text, nil, true
	}

	// пришла форма: большие файлы Go сам сохраняет во временную папку, а не держит в памяти
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		platform.BadRequest(w, "неверная форма")
		return "", nil, false
	}
	text := strings.TrimSpace(r.FormValue("text"))

	// файла в форме нет — это сообщение только с текстом
	part, header, err := r.FormFile("file")
	if err != nil {
		if text == "" {
			platform.BadRequest(w, "сообщение не может быть пустым")
			return "", nil, false
		}
		return text, nil, true
	}

	// тип файла: что прислал браузер, иначе «просто байты»
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	file := &files.Upload{
		Reader: part,
		Name:   header.Filename,
		Type:   contentType,
		Size:   header.Size,
	}

	return text, file, true
}

// Отдаёт файл; браузер покажет картинку или предложит скачать с исходным именем.
func writeFile(w http.ResponseWriter, file io.Reader, name, contentType string) {
	// тип и имя файла; имя кодируется, чтобы работала кириллица
	w.Header().Set("Content-Type", contentType)
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": name})
	w.Header().Set("Content-Disposition", disposition)

	// копируем файл в ответ
	io.Copy(w, file)
}
