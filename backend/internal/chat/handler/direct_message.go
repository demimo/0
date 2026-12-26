package handler

import (
	"net/http"

	"backend/internal/platform"
)

// GET /profiles/{id}/messages: моя личная переписка с пользователем id, по порядку отправки.
// Параметры after_id, before_id, limit — см. readListParams.
func (h *ChatHandler) ListDirectMessages(w http.ResponseWriter, r *http.Request) {
	// получаем id собеседника из пути
	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем, какие сообщения отдать
	afterID, beforeID, limit, ok := readListParams(w, r)
	if !ok {
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	list, err := h.chatService.ListDirectMessages(profileID, otherID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём сообщения
	platform.WriteJSON(w, 200, list)
}

// POST /profiles/{id}/messages: написать пользователю id.
func (h *ChatHandler) SendDirectMessage(w http.ResponseWriter, r *http.Request) {
	// получаем id получателя из пути
	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем текст и файл сообщения
	text, file, ok := readMessage(w, r)
	if !ok {
		return
	}
	defer file.Close()

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	message, err := h.chatService.SendDirectMessage(profileID, otherID, text, file)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём отправленное сообщение
	platform.WriteJSON(w, 201, message)
}

// GET /profiles/{id}/messages/{messageId}/file: скачать файл личного сообщения.
func (h *ChatHandler) GetDirectMessageFile(w http.ResponseWriter, r *http.Request) {
	// получаем id собеседника из пути
	otherID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// получаем id сообщения из пути
	messageID, err := platform.PathID(r, "messageId")
	if err != nil {
		platform.BadRequest(w, "неверный id сообщения")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	name, fileType, file, err := h.chatService.GetDirectMessageFile(profileID, otherID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	// отдаём файл
	writeFile(w, file, name, fileType)
}
