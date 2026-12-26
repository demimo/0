package handler

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"backend/internal/chat/service"
	filehandler "backend/internal/file/handler"
	filemodels "backend/internal/file/models"
	"backend/internal/platform"
)

type ChatHandler struct {
	chatService *service.ChatService
}

func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

func readListParams(w http.ResponseWriter, r *http.Request) (afterID, beforeID int64, limit int, ok bool) {
	afterID, err := platform.QueryID(r, "after_id")
	if err != nil {
		platform.BadRequest(w, "неверный after_id")
		return 0, 0, 0, false
	}

	beforeID, err = platform.QueryID(r, "before_id")
	if err != nil {
		platform.BadRequest(w, "неверный before_id")
		return 0, 0, 0, false
	}

	limit, err = platform.Limit(r)
	if err != nil {
		platform.BadRequest(w, "неверный limit")
		return 0, 0, 0, false
	}

	return afterID, beforeID, limit, true
}

func readMessage(w http.ResponseWriter, r *http.Request) (string, *filemodels.Upload, bool) {

	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		var req struct {
			Text string `json:"text"`
		}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			platform.BadRequest(w, "неверный JSON")
			return "", nil, false
		}

		text := strings.TrimSpace(req.Text)
		if text == "" {
			platform.BadRequest(w, "сообщение не может быть пустым")
			return "", nil, false
		}

		return text, nil, true
	}

	file, err := filehandler.ReadUpload(r)
	if err != nil {
		platform.WriteError(w, err)
		return "", nil, false
	}
	text := strings.TrimSpace(r.FormValue("text"))
	if file == nil && text == "" {
		platform.BadRequest(w, "сообщение не может быть пустым")
		return "", nil, false
	}

	return text, file, true
}

func writeFile(w http.ResponseWriter, file io.Reader, name, contentType string) {

	w.Header().Set("Content-Type", contentType)
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": name})
	w.Header().Set("Content-Disposition", disposition)

	io.Copy(w, file)
}
