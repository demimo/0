package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

// GET /me: свой аккаунт.
func (h *UserHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	account, err := h.userService.GetAccount(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём аккаунт
	platform.WriteJSON(w, 200, account)
}

// PUT /me: смена логина.
func (h *UserHandler) ChangeLogin(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		Login string `json:"login"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// проверяем, что логин передан
	login := strings.TrimSpace(req.Login)
	if login == "" {
		platform.BadRequest(w, "нужен login")
		return
	}

	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	account, err := h.userService.ChangeLogin(accountID, req.Login)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённый аккаунт
	platform.WriteJSON(w, 200, account)
}

// PUT /me/password: смена пароля.
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// проверяем длину нового пароля
	problem := checkPassword(req.NewPassword)
	if problem != "" {
		platform.BadRequest(w, problem)
		return
	}

	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)
	sessionID := platform.CurrentSessionID(r)

	// вызываем сервис
	err = h.userService.ChangePassword(accountID, sessionID, req.OldPassword, req.NewPassword)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

// POST /me/secret-code: выдаёт новый секретный код.
func (h *UserHandler) RegenerateSecretCode(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	code, err := h.userService.RegenerateSecretCode(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём новый код
	platform.WriteJSON(w, 200, map[string]string{"secret_code": code})
}

// DELETE /me: удаляет аккаунт.
func (h *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	err := h.userService.DeleteAccount(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// стираем куку сессии
	clearSessionCookie(w)

	w.WriteHeader(204)
}
