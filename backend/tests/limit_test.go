package tests

import (
	"net/http"
	"strings"
	"testing"
)

func TestBodyTooLarge(t *testing.T) {
	me, _ := register(t)

	// JSON больше 1 МБ — 413
	huge := strings.Repeat("а", 1<<20)
	expect(t, "огромное сообщение", me.do("PUT", "/me/profile", map[string]string{"bio": huge}), http.StatusRequestEntityTooLarge)
}

func TestLoginAttempts(t *testing.T) {
	_, login := register(t)
	c := newClient(t)

	// 5 неверных паролей подряд — 401
	for i := 0; i < 5; i++ {
		expect(t, "неверный пароль", c.do("POST", "/login", map[string]string{"login": login, "password": "wrong-password"}), http.StatusUnauthorized)
	}

	// дальше вход закрыт даже с верным паролем — 429
	expect(t, "после 5 попыток", c.do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusTooManyRequests)
}
