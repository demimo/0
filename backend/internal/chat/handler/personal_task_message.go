package handler

import (
	"net/http"

	"backend/internal/platform"
)

// GET /personal-tasks/{id}/messages: сообщения личной задачи по порядку отправки.
// Параметры after_id, before_id, limit — см. readListParams.
func (h *ChatHandler) ListPersonalTaskMessages(w http.ResponseWriter, r *http.Request) {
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
	list, err := h.chatService.ListPersonalTaskMessages(profileID, taskID, afterID, beforeID, limit)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём сообщения
	platform.WriteJSON(w, 200, list)
}

// POST /personal-tasks/{id}/messages: написать в личную задачу.
func (h *ChatHandler) SendPersonalTaskMessage(w http.ResponseWriter, r *http.Request) {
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
	message, err := h.chatService.SendPersonalTaskMessage(profileID, taskID, text, file)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём отправленное сообщение
	platform.WriteJSON(w, 201, message)
}

// GET /personal-tasks/{id}/messages/{messageId}/file: скачать файл сообщения.
func (h *ChatHandler) GetPersonalTaskMessageFile(w http.ResponseWriter, r *http.Request) {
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
	name, fileType, file, err := h.chatService.GetPersonalTaskMessageFile(profileID, taskID, messageID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	// отдаём файл
	writeFile(w, file, name, fileType)
}
