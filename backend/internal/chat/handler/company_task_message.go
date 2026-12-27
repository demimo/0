package handler

import (
	"net/http"

	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *ChatHandler) ListCompanyTaskMessages(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	afterID, beforeID, limit, ok := readListParams(w, r)
	if !ok {
		return
	}

	profileID := platform.CurrentProfileID(r)

	list, err := h.chatService.ListCompanyTaskMessages(profileID, taskID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *ChatHandler) SendCompanyTaskMessage(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	text, uploadID, ok := readMessage(w, r)
	if !ok {
		return
	}

	profileID := platform.CurrentProfileID(r)

	message, err := h.chatService.SendCompanyTaskMessage(profileID, taskID, text, uploadID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, message)
}

func (h *ChatHandler) GetCompanyTaskMessageFile(w http.ResponseWriter, r *http.Request) {

	taskID, err := platform.PathID(r, "id")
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

	url, err := h.chatService.GetCompanyTaskMessageFile(profileID, taskID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	filehandler.WriteDownload(w, url)
}
