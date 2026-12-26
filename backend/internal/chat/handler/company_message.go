package handler

import (
	"net/http"

	"backend/internal/platform"
)

func (h *ChatHandler) ListCompanyMessages(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	afterID, beforeID, limit, ok := readListParams(w, r)
	if !ok {
		return
	}

	profileID := platform.CurrentProfileID(r)

	list, err := h.chatService.ListCompanyMessages(profileID, companyID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *ChatHandler) SendCompanyMessage(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	text, file, ok := readMessage(w, r)
	if !ok {
		return
	}
	defer file.Close()

	profileID := platform.CurrentProfileID(r)

	message, err := h.chatService.SendCompanyMessage(profileID, companyID, text, file)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, message)
}

func (h *ChatHandler) GetCompanyMessageFile(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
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

	name, fileType, file, err := h.chatService.GetCompanyMessageFile(profileID, companyID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	writeFile(w, file, name, fileType)
}
