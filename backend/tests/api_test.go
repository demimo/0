// Тесты API. Обращаются к запущенному серверу (docker compose up).
// Порт берётся из APP_PORT в backend/.env — тот же, на котором его запустил docker compose.
// Запуск: go test ./tests -v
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

// Адрес приложения: http://127.0.0.1:<APP_PORT из backend/.env>.
// Именно 127.0.0.1, а не localhost: localhost может уйти в IPv6,
// а прокси Docker Desktop на Windows по нему иногда не отвечает.
func baseURL() string {
	return "http://127.0.0.1:" + envValue("APP_PORT")
}

// Читает настройку из backend/.env — те же, с которыми запущен docker compose.
func envValue(key string) string {
	// go test запускает тесты из папки пакета (backend/tests) — .env на уровень выше
	data, err := os.ReadFile("../.env")
	if err != nil {
		panic("нет backend/.env — скопируйте .env.example в .env")
	}

	// ищем строку КЛЮЧ=...
	for _, line := range strings.Split(string(data), "\n") {
		value, found := strings.CutPrefix(strings.TrimSpace(line), key+"=")
		if found {
			return value
		}
	}

	panic("в backend/.env нет " + key)
}

// client — пользователь API со своей кукой сессии (как отдельный браузер).
type client struct {
	t       *testing.T
	session string
}

// response — ответ сервера: код и разобранное JSON-тело.
type response struct {
	status int
	body   map[string]any
	list   []any
}

func newClient(t *testing.T) *client {
	return &client{t: t}
}

// Отправляет запрос и запоминает куку сессии, если сервер её поставил.
func (c *client) do(method, path string, body any) response {
	c.t.Helper()

	// собираем тело запроса
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL()+path, reader)
	if err != nil {
		c.t.Fatal(err)
	}

	// прикладываем куку сессии
	if c.session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	}

	return c.send(req)
}

// Отправляет готовый запрос, запоминает куку и разбирает ответ.
func (c *client) send(req *http.Request) response {
	c.t.Helper()

	// отправляем запрос
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("сервер недоступен (запущен ли docker compose?): %v", err)
	}
	defer resp.Body.Close()

	// запоминаем или стираем куку, если сервер её прислал
	for _, ck := range resp.Cookies() {
		if ck.Name == "session" {
			if ck.MaxAge < 0 {
				c.session = ""
			} else {
				c.session = ck.Value
			}
		}
	}

	// разбираем тело: объект или список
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

// Проверяет код ответа.
func expect(t *testing.T, step string, got response, want int) {
	t.Helper()
	if got.status != want {
		t.Fatalf("%s: код %d, ожидали %d, тело: %v", step, got.status, want, got.body)
	}
}

// Даёт новый логин на каждый запуск: база между запусками не чистится.
func uniqueLogin(prefix string) string {
	return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
}

// Регистрирует нового пользователя и возвращает клиента и логин.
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
	// регистрация ставит куку и возвращает аккаунт и профиль
	c, login := register(t)
	if c.session == "" {
		t.Fatal("после регистрации нет куки сессии")
	}

	// с кукой /me работает
	me := c.do("GET", "/me", nil)
	expect(t, "GET /me", me, http.StatusOK)
	if me.body["login"] != login {
		t.Fatalf("логин %v, ожидали %v", me.body["login"], login)
	}
	if me.body["secret_code"] == "" {
		t.Fatal("нет секретного кода")
	}

	// токена в ответе нет
	if strings.Contains(fmt.Sprint(me.body), c.session) {
		t.Fatal("токен сессии попал в тело ответа")
	}
}

func TestRegisterValidation(t *testing.T) {
	c := newClient(t)

	// занятый логин, в другом регистре и с пробелами
	_, login := register(t)
	res := c.do("POST", "/register", map[string]string{
		"login": "  " + strings.ToUpper(login) + " ", "password": "secret123", "display_name": "x",
	})
	expect(t, "занятый логин", res, http.StatusConflict)

	// короткий пароль
	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": "123", "display_name": "x",
	})
	expect(t, "короткий пароль", res, http.StatusBadRequest)

	// слишком длинный пароль (40 кириллических букв = 80 байт)
	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": strings.Repeat("я", 40), "display_name": "x",
	})
	expect(t, "длинный пароль", res, http.StatusBadRequest)

	// пустое имя
	res = c.do("POST", "/register", map[string]string{
		"login": uniqueLogin("u"), "password": "secret123", "display_name": " ",
	})
	expect(t, "пустое имя", res, http.StatusBadRequest)
}

func TestUnauthorized(t *testing.T) {
	c := newClient(t)

	// без куки закрытые маршруты отвечают 401
	expect(t, "GET /me", c.do("GET", "/me", nil), http.StatusUnauthorized)
	expect(t, "GET /me/sessions", c.do("GET", "/me/sessions", nil), http.StatusUnauthorized)

	// с несуществующим токеном тоже 401
	c.session = "nonexistent"
	expect(t, "чужой токен", c.do("GET", "/me", nil), http.StatusUnauthorized)

	// выход без входа — не ошибка
	expect(t, "logout", newClient(t).do("POST", "/logout", nil), http.StatusNoContent)
}

func TestLoginLogout(t *testing.T) {
	_, login := register(t)

	// вход в другом регистре
	c := newClient(t)
	res := c.do("POST", "/login", map[string]string{"login": strings.ToUpper(login), "password": "secret123"})
	expect(t, "вход", res, http.StatusOK)

	// неверный пароль
	res = newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "wrong12345"})
	expect(t, "неверный пароль", res, http.StatusUnauthorized)

	// выход стирает куку, после него /me не пускает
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

	// свой профиль
	mine := c.do("GET", "/me/profile", nil)
	expect(t, "GET /me/profile", mine, http.StatusOK)
	if mine.body["display_name"] != "Иван" {
		t.Fatalf("имя %v", mine.body["display_name"])
	}

	// обновление: меняются только переданные поля
	res := c.do("PUT", "/me/profile", map[string]string{"bio": "привет"})
	expect(t, "обновление", res, http.StatusOK)
	if res.body["bio"] != "привет" || res.body["display_name"] != "Иван" {
		t.Fatalf("профиль после обновления: %v", res.body)
	}

	// публичный профиль по id, без куки
	id := int64(mine.body["id"].(float64))
	pub := newClient(t).do("GET", fmt.Sprintf("/profiles/%d", id), nil)
	expect(t, "публичный профиль", pub, http.StatusOK)
	if pub.body["bio"] != "привет" {
		t.Fatalf("bio %v", pub.body["bio"])
	}

	// ошибки валидации
	expect(t, "пустое имя", c.do("PUT", "/me/profile", map[string]string{"display_name": "  "}), http.StatusBadRequest)

	// несуществующий профиль
	expect(t, "нет профиля", c.do("GET", "/profiles/999999999", nil), http.StatusNotFound)
}

func TestSessions(t *testing.T) {
	a, login := register(t)

	// второе устройство
	b := newClient(t)
	expect(t, "вход b", b.do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusOK)

	// в списке две сессии, текущая помечена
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

	// завершаем сессию b с устройства a
	expect(t, "завершение", a.do("DELETE", fmt.Sprintf("/me/sessions/%d", int64(otherID)), nil), http.StatusNoContent)
	expect(t, "b после завершения", b.do("GET", "/me", nil), http.StatusUnauthorized)
	expect(t, "a работает", a.do("GET", "/me", nil), http.StatusOK)

	// чужую сессию завершить нельзя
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

	// неверный старый пароль — 403, сессия при этом жива
	res := a.do("PUT", "/me/password", map[string]string{"old_password": "bad", "new_password": "newpass123"})
	expect(t, "неверный старый", res, http.StatusForbidden)
	expect(t, "a жив", a.do("GET", "/me", nil), http.StatusOK)

	// смена пароля
	res = a.do("PUT", "/me/password", map[string]string{"old_password": "secret123", "new_password": "newpass123"})
	expect(t, "смена", res, http.StatusNoContent)

	// текущая сессия осталась, другие завершены
	expect(t, "a после смены", a.do("GET", "/me", nil), http.StatusOK)
	expect(t, "b после смены", b.do("GET", "/me", nil), http.StatusUnauthorized)

	// вход: старый пароль не подходит, новый подходит
	expect(t, "старый пароль", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusUnauthorized)
	expect(t, "новый пароль", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "newpass123"}), http.StatusOK)
}

func TestSecretCode(t *testing.T) {
	c, _ := register(t)
	before := c.do("GET", "/me", nil).body["secret_code"]

	// новый код отличается от старого и виден в /me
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

	// новый логин сохраняется в нижнем регистре
	newLogin := uniqueLogin("new")
	res := c.do("PUT", "/me", map[string]string{"login": strings.ToUpper(newLogin)})
	expect(t, "смена логина", res, http.StatusOK)
	if res.body["login"] != newLogin {
		t.Fatalf("логин %v, ожидали %v", res.body["login"], newLogin)
	}

	// занятый логин
	expect(t, "занятый", c.do("PUT", "/me", map[string]string{"login": taken}), http.StatusConflict)

	// по новому логину можно войти
	expect(t, "вход", newClient(t).do("POST", "/login", map[string]string{"login": newLogin, "password": "secret123"}), http.StatusOK)
}

func TestDeleteAccount(t *testing.T) {
	c, login := register(t)
	profileID := int64(c.do("GET", "/me/profile", nil).body["id"].(float64))

	// удаление стирает куку
	expect(t, "удаление", c.do("DELETE", "/me", nil), http.StatusNoContent)
	if c.session != "" {
		t.Fatal("кука не стёрта")
	}

	// войти больше нельзя, профиль удалён вместе с аккаунтом
	expect(t, "вход", newClient(t).do("POST", "/login", map[string]string{"login": login, "password": "secret123"}), http.StatusUnauthorized)
	expect(t, "профиль", newClient(t).do("GET", fmt.Sprintf("/profiles/%d", profileID), nil), http.StatusNotFound)
}
