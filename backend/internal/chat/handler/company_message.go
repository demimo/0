package handler

import (
	"net/http"

	"backend/internal/platform"
)

// GET /companies/{id}/messages: общий чат компании по порядку отправки.
// Параметры after_id, before_id, limit — см. readListParams.
func (h *ChatHandler) ListCompanyMessages(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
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
	list, err := h.chatService.ListCompanyMessages(profileID, companyID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём сообщения
	platform.WriteJSON(w, 200, list)
}

// POST /companies/{id}/messages: написать в общий чат компании.
func (h *ChatHandler) SendCompanyMessage(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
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
	message, err := h.chatService.SendCompanyMessage(profileID, companyID, text, file)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём отправленное сообщение
	platform.WriteJSON(w, 201, message)
}

// GET /companies/{id}/messages/{messageId}/file: скачать файл сообщения.
func (h *ChatHandler) GetCompanyMessageFile(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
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
	name, fileType, file, err := h.chatService.GetCompanyMessageFile(profileID, companyID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	// отдаём файл
	writeFile(w, file, name, fileType)
}
