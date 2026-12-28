package handler

import (
	"net/http"

	"backend/internal/chat/models"
	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *ChatHandler) ListChats(w http.ResponseWriter, r *http.Request) {

	list, err := h.chatService.ListChats(platform.CurrentProfileID(r))
	platform.Respond(w, http.StatusOK, list, err)
}

func (h *ChatHandler) RegisterMessages(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc, path string, kind models.Kind) {
	handle := func(method, suffix string, run func(http.ResponseWriter, *http.Request, int64, int64)) {
		mux.HandleFunc(method+" "+path+"/{id}/messages"+suffix, auth(platform.WithID(run)))
	}
	handle("GET", "", func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		after, before, limit, ok := readListParams(w, r)
		if !ok {
			return
		}
		list, err := h.chatService.List(kind, profileID, id, after, before, limit)
		platform.Respond(w, http.StatusOK, list, err)
	})
	handle("POST", "", func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		text, uploadID, ok := readMessage(w, r)
		if !ok {
			return
		}
		message, err := h.chatService.Send(kind, profileID, id, text, uploadID)
		platform.Respond(w, http.StatusCreated, message, err)
	})
	handle("GET", "/{messageId}/file", func(w http.ResponseWriter, r *http.Request, profileID, id int64) {
		messageID, err := platform.PathID(r, "messageId")
		if err != nil {
			platform.BadRequest(w, "неверный id сообщения")
			return
		}
		url, err := h.chatService.FileURL(kind, profileID, id, messageID)
		if err != nil {
			platform.WriteError(w, err)
			return
		}
		filehandler.WriteDownload(w, url)
	})
}
