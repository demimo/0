package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func baseURL() string {
	return "http://127.0.0.1:" + envValue("APP_PORT")
}

func envValue(key string) string {

	data, err := os.ReadFile("../.env")
	if err != nil {
		panic("нет backend/.env — скопируйте .env.example в .env")
	}

	for _, line := range strings.Split(string(data), "\n") {
		value, found := strings.CutPrefix(strings.TrimSpace(line), key+"=")
		if found {
			return value
		}
	}

	panic("в backend/.env нет " + key)
}

type client struct {
	t       *testing.T
	session string
}

type response struct {
	status int
	body   map[string]any
	list   []any
}

func newClient(t *testing.T) *client {
	return &client{t: t}
}

func (c *client) do(method, path string, body any) response {
	c.t.Helper()

	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL()+path, reader)
	if err != nil {
		c.t.Fatal(err)
	}

	if c.session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	}

	return c.send(req)
}

func (c *client) send(req *http.Request) response {
	c.t.Helper()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("сервер недоступен (запущен ли docker compose?): %v", err)
	}
	defer resp.Body.Close()

	for _, ck := range resp.Cookies() {
		if ck.Name == "session" {
			if ck.MaxAge < 0 {
				c.session = ""
			} else {
				c.session = ck.Value
			}
		}
	}

	res := response{status: resp.StatusCode}
	raw, _ := io.ReadAll(resp.Body)
	if len(raw) > 0 {
		if raw[0] == '[' {
			json.Unmarshal(raw, &res.list)
		} else {
			json.Unmarshal(raw, &res.body)
		}
	}
	return res
}

func expect(t *testing.T, step string, got response, want int) {
	t.Helper()
	if got.status != want {
		t.Fatalf("%s: код %d, ожидали %d, тело: %v", step, got.status, want, got.body)
	}
}

func uniqueLogin(prefix string) string {
	return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
}

func register(t *testing.T) (*client, string) {
	t.Helper()
	c := newClient(t)
	login := uniqueLogin("user")
	res := c.do("POST", "/register", map[string]string{
		"login": login, "password": "secret123", "display_name": "Иван",
	})
	expect(t, "регистрация", res, http.StatusCreated)
	return c, login
}

func TestRegister(t *testing.T) {

	c, login := register(t)
	if c.session == "" {
		t.Fatal("после регистрации нет куки сессии")
	}

	me := c.do("GET", "/me", nil)
	expect(t, "GET /me", me, http.StatusOK)
	if me.body["login"] != login {
		t.Fatalf("логин %v, ожидали %v", me.body["login"], login)
	}
	if me.body["secret_code"] == "" {
		t.Fatal("нет секретного кода")
	}

	if strings.Contains(fmt.Sprint(me.body), c.session) {
		t.Fatal("токен сессии попал в тело ответа")
	}
}

func TestRegisterValidation(t *testing.T) {
	c := newClient(t)

	_, login := register(t)
	res := c.do("POST", "/register", map[string]string{
		"login": "  " + strings.ToUpper(login) + " ", "password": "secret123", "display_name": "x",
	})
	expect(t, "занятый логин", res, http.StatusConflict)

	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": "123", "display_name": "x",
	})
	expect(t, "короткий пароль", res, http.StatusBadRequest)

	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": strings.Repeat("я", 40), "display_name": "x",
	})
	expect(t, "длинный пароль", res, http.StatusBadRequest)

	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": "secret123", "display_name": " ",
	})
	expect(t, "пустое имя", res, http.StatusBadRequest)
}

func TestUnauthorized(t *testing.T) {
	c := newClient(t)

	expect(t, "GET /me", c.do("GET", "/me", nil), http.StatusUnauthorized)
	expect(t, "GET /me/sessions", c.do("GET", "/me/sessions", nil), http.StatusUnauthorized)

	c.session = "nonexistent"
	expect(t, "чужой токен", c.do("GET", "/me", nil), http.StatusUnauthorized)

	expect(t, "logout", newClient(t).do("POST", "/logout", nil), http.StatusNoContent)
}

func TestLoginLogout(t *testing.T) {
	_, login := register(t)

	c := newClient(t)
	res := c.do("POST", "/login", map[string]string{"login": strings.ToUpper(login), "password": "secret123"})
	expect(t, "вход", res, http.StatusOK)

	res = newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "wrong12345"})
	expect(t, "неверный пароль", res, http.StatusUnauthorized)

	token := c.session
	expect(t, "выход", c.do("POST", "/logout", nil), http.StatusNoContent)
	if c.session != "" {
		t.Fatal("кука не стёрта")
	}
	c.session = token
	expect(t, "старый токен", c.do("GET", "/me", nil), http.StatusUnauthorized)
}

func TestProfile(t *testing.T) {
	c, _ := register(t)

	mine := c.do("GET", "/me/profile", nil)
	expect(t, "GET /me/profile", mine, http.StatusOK)
	if mine.body["display_name"] != "Иван" {
		t.Fatalf("имя %v", mine.body["display_name"])
	}

	res := c.do("PUT", "/me/profile", map[string]string{"bio": "привет"})
	expect(t, "обновление", res, http.StatusOK)
	if res.body["bio"] != "привет" || res.body["display_name"] != "Иван" {
		t.Fatalf("профиль после обновления: %v", res.body)
	}

	id := int64(mine.body["id"].(float64))
	pub := newClient(t).do("GET", fmt.Sprintf("/profiles/%d", id), nil)
	expect(t, "публичный профиль", pub, http.StatusOK)
	if pub.body["bio"] != "привет" {
		t.Fatalf("bio %v", pub.body["bio"])
	}

	expect(t, "пустое имя", c.do("PUT", "/me/profile", map[string]string{"display_name": "  "}), http.StatusBadRequest)

	expect(t, "нет профиля", c.do("GET", "/profiles/999999999", nil), http.StatusNotFound)
}

func TestSessions(t *testing.T) {
	a, login := register(t)

	b := newClient(t)
	expect(t, "вход b", b.do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusOK)

	list := a.do("GET", "/me/sessions", nil)
	expect(t, "список", list, http.StatusOK)
	if len(list.list) != 2 {
		t.Fatalf("сессий %d, ожидали 2", len(list.list))
	}
	var otherID float64
	currentCount := 0
	for _, item := range list.list {
		s := item.(map[string]any)
		if s["current"] == true {
			currentCount++
		} else {
			otherID = s["id"].(float64)
		}
	}
	if currentCount != 1 {
		t.Fatalf("текущих сессий %d, ожидали 1", currentCount)
	}

	expect(t, "завершение", a.do("DELETE", fmt.Sprintf("/me/sessions/%d", int64(otherID)), nil), http.StatusNoContent)
	expect(t, "b после завершения", b.do("GET", "/me", nil), http.StatusUnauthorized)
	expect(t, "a работает", a.do("GET", "/me", nil), http.StatusOK)

	c, _ := register(t)
	cs := c.do("GET", "/me/sessions", nil)
	cID := int64(cs.list[0].(map[string]any)["id"].(float64))
	expect(t, "чужая сессия", a.do("DELETE", fmt.Sprintf("/me/sessions/%d", cID), nil), http.StatusNotFound)
	expect(t, "c работает", c.do("GET", "/me", nil), http.StatusOK)
}

func TestChangePassword(t *testing.T) {
	a, login := register(t)
	b := newClient(t)
	b.do("POST", "/login", map[string]string{"login": login, "password": "secret123"})

	res := a.do("PUT", "/me/password", map[string]string{"old_password": "bad", "new_password": "newpass123"})
	expect(t, "неверный старый", res, http.StatusForbidden)
	expect(t, "a жив", a.do("GET", "/me", nil), http.StatusOK)

	res = a.do("PUT", "/me/password", map[string]string{"old_password": "secret123", "new_password": "newpass123"})
	expect(t, "смена", res, http.StatusNoContent)

	expect(t, "a после смены", a.do("GET", "/me", nil), http.StatusOK)
	expect(t, "b после смены", b.do("GET", "/me", nil), http.StatusUnauthorized)

	expect(t, "старый пароль", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusUnauthorized)
	expect(t, "новый пароль", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "newpass123"}), http.StatusOK)
}

func TestSecretCode(t *testing.T) {
	c, _ := register(t)
	before := c.do("GET", "/me", nil).body["secret_code"]

	res := c.do("POST", "/me/secret-code", nil)
	expect(t, "перевыпуск", res, http.StatusOK)
	if res.body["secret_code"] == before {
		t.Fatal("код не изменился")
	}
	if c.do("GET", "/me", nil).body["secret_code"] != res.body["secret_code"] {
		t.Fatal("в /me старый код")
	}
}

func TestChangeLogin(t *testing.T) {
	c, _ := register(t)
	_, taken := register(t)

	newLogin := uniqueLogin("new")
	res := c.do("PUT", "/me", map[string]string{"login": strings.ToUpper(newLogin)})
	expect(t, "смена логина", res, http.StatusOK)
	if res.body["login"] != newLogin {
		t.Fatalf("логин %v, ожидали %v", res.body["login"], newLogin)
	}

	expect(t, "занятый", c.do("PUT", "/me", map[string]string{"login": taken}), http.StatusConflict)

	expect(t, "вход", newClient(t).do("POST", "/login", map[string]string{"login": newLogin, "password": "secret123"}), http.StatusOK)
}

func TestDeleteAccount(t *testing.T) {
	c, login := register(t)
	profileID := int64(c.do("GET", "/me/profile", nil).body["id"].(float64))

	expect(t, "удаление", c.do("DELETE", "/me", nil), http.StatusNoContent)
	if c.session != "" {
		t.Fatal("кука не стёрта")
	}

	expect(t, "вход", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusUnauthorized)
	expect(t, "профиль", newClient(t).do("GET", fmt.Sprintf("/profiles/%d", profileID), nil), http.StatusNotFound)
}
