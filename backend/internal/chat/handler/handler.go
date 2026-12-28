package handler

import (
	"net/http"
	"strings"

	"backend/internal/chat/service"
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

	beforeID, limit, ok = platform.ReadPage(w, r)
	return afterID, beforeID, limit, ok
}

func readMessage(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	var req struct {
		Text     string `json:"text"`
		UploadID string `json:"upload_id"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return "", "", false
	}
	text := strings.TrimSpace(req.Text)
	if text == "" && req.UploadID == "" {
		platform.BadRequest(w, "сообщение не может быть пустым")
		return "", "", false
	}
	return text, req.UploadID, true
}
