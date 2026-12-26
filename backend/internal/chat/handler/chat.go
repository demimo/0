package handler

import (
	"net/http"

	"backend/internal/platform"
)

func (h *ChatHandler) ListChats(w http.ResponseWriter, r *http.Request) {

	profileID := platform.CurrentProfileID(r)

	list, err := h.chatService.ListChats(profileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}
