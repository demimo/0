package handler

import (
	"net/http"

	"backend/internal/platform"
)

// GET /company-tasks/{id}/messages: сообщения задачи компании по порядку отправки.
// Параметры after_id, before_id, limit — см. readListParams.
func (h *ChatHandler) ListCompanyTaskMessages(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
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
	list, err := h.chatService.ListCompanyTaskMessages(profileID, taskID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём сообщения
	platform.WriteJSON(w, 200, list)
}

// POST /company-tasks/{id}/messages: написать в задачу компании.
func (h *ChatHandler) SendCompanyTaskMessage(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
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
	message, err := h.chatService.SendCompanyTaskMessage(profileID, taskID, text, file)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём отправленное сообщение
	platform.WriteJSON(w, 201, message)
}

// GET /company-tasks/{id}/messages/{messageId}/file: скачать файл сообщения.
func (h *ChatHandler) GetCompanyTaskMessageFile(w http.ResponseWriter, r *http.Request) {
	// получаем id задачи из пути
	taskID, err := platform.PathID(r, "id")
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
	name, fileType, file, err := h.chatService.GetCompanyTaskMessageFile(profileID, taskID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	// отдаём файл
	writeFile(w, file, name, fileType)
}
