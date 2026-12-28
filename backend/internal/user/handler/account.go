package handler

import (
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *UserHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountID := platform.CurrentAccountID(r)

	account, err := h.userService.GetAccount(accountID)
	platform.Respond(w, 200, account, err)
}

func (h *UserHandler) ChangeLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login string `json:"login"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}

	login := strings.TrimSpace(req.Login)
	if login == "" {
		platform.BadRequest(w, "нужен login")
		return
	}

	accountID := platform.CurrentAccountID(r)

	account, err := h.userService.ChangeLogin(accountID, req.Login)
	platform.Respond(w, 200, account, err)
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}

	problem := checkPassword(req.NewPassword)
	if problem != "" {
		platform.BadRequest(w, problem)
		return
	}

	accountID := platform.CurrentAccountID(r)
	sessionID := platform.CurrentSessionID(r)

	platform.Respond(w, http.StatusNoContent, nil, h.userService.ChangePassword(accountID, sessionID, req.OldPassword, req.NewPassword))
}

func (h *UserHandler) RegenerateSecretCode(w http.ResponseWriter, r *http.Request) {
	accountID := platform.CurrentAccountID(r)

	code, err := h.userService.RegenerateSecretCode(accountID)
	platform.Respond(w, 200, map[string]string{"secret_code": code}, err)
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
