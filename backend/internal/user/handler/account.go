package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *UserHandler) GetAccount(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)

	account, err := h.userService.GetAccount(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, account)
}

func (h *UserHandler) ChangeLogin(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Login string `json:"login"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	login := strings.TrimSpace(req.Login)
	if login == "" {
		platform.BadRequest(w, "нужен login")
		return
	}

	accountID := platform.CurrentAccountID(r)

	account, err := h.userService.ChangeLogin(accountID, req.Login)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, account)
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	problem := checkPassword(req.NewPassword)
	if problem != "" {
		platform.BadRequest(w, problem)
		return
	}

	accountID := platform.CurrentAccountID(r)
	sessionID := platform.CurrentSessionID(r)

	err = h.userService.ChangePassword(accountID, sessionID, req.OldPassword, req.NewPassword)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

func (h *UserHandler) RegenerateSecretCode(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)

	code, err := h.userService.RegenerateSecretCode(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, map[string]string{"secret_code": code})
}

func (h *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)

	err := h.userService.DeleteAccount(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	clearSessionCookie(w)

	w.WriteHeader(204)
}
