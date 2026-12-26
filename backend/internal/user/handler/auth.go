package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
	"backend/internal/user/service"
)

func (h *UserHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cookie, err := r.Cookie("session")
		if err != nil {
			platform.WriteError(w, service.ErrUnauthorized)
			return
		}

		sess, err := h.userService.Authenticate(cookie.Value)
		if err != nil {
			platform.WriteError(w, err)
			return
		}

		next(w, platform.WithCurrent(r, sess.AccountID, sess.ProfileID, sess.ID))
	}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Login       string `json:"login"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	login := strings.TrimSpace(req.Login)
	name := strings.TrimSpace(req.DisplayName)
	if login == "" || name == "" {
		platform.BadRequest(w, "нужны login, password и display_name")
		return
	}

	problem := checkPassword(req.Password)
	if problem != "" {
		platform.BadRequest(w, problem)
		return
	}

	account, profile, sess, err := h.userService.Register(req.Login, req.Password, req.DisplayName, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	setSessionCookie(w, sess)

	platform.WriteJSON(w, 201, map[string]any{"account": account, "profile": profile})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	account, profile, sess, err := h.userService.Login(req.Login, req.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	setSessionCookie(w, sess)

	platform.WriteJSON(w, 200, map[string]any{"account": account, "profile": profile})
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session")

	if err == nil {
		err = h.userService.Logout(cookie.Value)
		if err != nil {
			platform.WriteError(w, err)
			return
		}
	}

	clearSessionCookie(w)

	w.WriteHeader(204)
}

func (h *UserHandler) ListSessions(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)
	sessionID := platform.CurrentSessionID(r)

	list, err := h.userService.ListSessions(accountID, sessionID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *UserHandler) EndSession(w http.ResponseWriter, r *http.Request) {

	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	accountID := platform.CurrentAccountID(r)

	err = h.userService.EndSession(accountID, id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
