package handler

import (
	"net/http"
	"time"

	"backend/internal/user/models"
	"backend/internal/user/service"
)

// UserHandler — все HTTP-обработчики модуля user.
type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Проверяет длину пароля.
// Возвращает текст проблемы или пустую строку, если пароль подходит.
func checkPassword(password string) string {
	// слишком короткий
	if len(password) < 8 {
		return "пароль должен быть не короче 8 символов"
	}

	// слишком длинный: bcrypt не принимает больше 72 байт (кириллица — 2 байта на букву)
	if len(password) > 72 {
		return "пароль слишком длинный"
	}

	return ""
}

// Ставит куку с токеном на срок жизни сессии.
func setSessionCookie(w http.ResponseWriter, s *models.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    s.Token,
		Path:     "/",
		Expires:  s.ExpiresAt,
		MaxAge:   int(time.Until(s.ExpiresAt).Seconds()),
		HttpOnly: true, // кука недоступна из JavaScript
		Secure:   true, // кука передаётся только по HTTPS (localhost — исключение)
		SameSite: http.SameSiteLaxMode,
	})
}

// Ставит просроченную куку — браузер её удалит.
func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}
