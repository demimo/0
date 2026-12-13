package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
	"backend/internal/user/service"
)

// Проверка входа: пускает к обработчику next только вошедшего пользователя
// и запоминает в запросе, кто он. Не вошёл — отвечает 401 и next не вызывает.
func (h *UserHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// достаём куку сессии из запроса; куки нет — не вошёл
		cookie, err := r.Cookie("session")
		if err != nil {
			platform.WriteError(w, service.ErrUnauthorized)
			return
		}

		// ищем сессию по токену из куки; не найдена или истекла — не вошёл
		sess, err := h.userService.Authenticate(cookie.Value)
		if err != nil {
			platform.WriteError(w, err)
			return
		}

		// запоминаем в запросе, кто его отправил, и вызываем обработчик
		next(w, platform.WithCurrent(r, sess.AccountID, sess.ProfileID, sess.ID))
	}
}

// POST /register: создаёт аккаунт и профиль и сразу входит.
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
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

	// проверяем обязательные поля
	login := strings.TrimSpace(req.Login)
	name := strings.TrimSpace(req.DisplayName)
	if login == "" || name == "" {
		platform.BadRequest(w, "нужны login, password и display_name")
		return
	}

	// проверяем длину пароля
	problem := checkPassword(req.Password)
	if problem != "" {
		platform.BadRequest(w, problem)
		return
	}

	// вызываем сервис
	account, profile, sess, err := h.userService.Register(req.Login, req.Password, req.DisplayName, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// ставим куку сессии
	setSessionCookie(w, sess)

	// отдаём аккаунт и профиль
	platform.WriteJSON(w, 201, map[string]any{"account": account, "profile": profile})
}

// POST /login: проверяет логин и пароль и входит.
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// вызываем сервис
	account, profile, sess, err := h.userService.Login(req.Login, req.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// ставим куку сессии
	setSessionCookie(w, sess)

	// отдаём аккаунт и профиль
	platform.WriteJSON(w, 200, map[string]any{"account": account, "profile": profile})
}

// POST /logout: закрывает сессию и стирает куку.
// Выйти, не войдя, — не ошибка: куку стираем в любом случае.
func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// достаём куку сессии из запроса
	cookie, err := r.Cookie("session")

	// кука есть — закрываем её сессию
	if err == nil {
		err = h.userService.Logout(cookie.Value)
		if err != nil {
			platform.WriteError(w, err)
			return
		}
	}

	// стираем куку сессии
	clearSessionCookie(w)

	w.WriteHeader(204)
}

// GET /me/sessions: список устройств, где выполнен вход.
func (h *UserHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)
	sessionID := platform.CurrentSessionID(r)

	// вызываем сервис
	list, err := h.userService.ListSessions(accountID, sessionID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём список сессий
	platform.WriteJSON(w, 200, list)
}

// DELETE /me/sessions/{id}: завершает сессию на другом устройстве.
func (h *UserHandler) EndSession(w http.ResponseWriter, r *http.Request) {
	// получаем id сессии из пути
	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	err = h.userService.EndSession(accountID, id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
