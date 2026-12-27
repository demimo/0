package handler

import (
	"net/http"

	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *ChatHandler) ListDirectMessages(w http.ResponseWriter, r *http.Request) {

	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	afterID, beforeID, limit, ok := readListParams(w, r)
	if !ok {
		return
	}

	profileID := platform.CurrentProfileID(r)

	list, err := h.chatService.ListDirectMessages(profileID, otherID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *ChatHandler) SendDirectMessage(w http.ResponseWriter, r *http.Request) {

	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	text, uploadID, ok := readMessage(w, r)
	if !ok {
		return
	}

	profileID := platform.CurrentProfileID(r)

	message, err := h.chatService.SendDirectMessage(profileID, otherID, text, uploadID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, message)
}

func (h *ChatHandler) GetDirectMessageFile(w http.ResponseWriter, r *http.Request) {

	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	messageID, err := platform.PathID(r, "messageId")
	if err != nil {
		platform.BadRequest(w, "неверный id сообщения")
		return
	}

	profileID := platform.CurrentProfileID(r)

	url, err := h.chatService.GetDirectMessageFile(profileID, otherID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	filehandler.WriteDownload(w, url)
}
