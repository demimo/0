package handler

import (
	"net/http"

	"backend/internal/platform"
)

// GET /me/chats: все мои переписки для списка «Сообщения», свежие первыми.
func (h *ChatHandler) ListChats(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	list, err := h.chatService.ListChats(profileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём переписки
	platform.WriteJSON(w, 200, list)
}
