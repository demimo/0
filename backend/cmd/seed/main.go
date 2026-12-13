// Заполняет приложение тестовыми данными через API: пользователи с аватарами,
// личные переписки, компании с участниками и ролями, задачи, личные задачи,
// сообщения и файлы.
//
// Запуск из папки backend при поднятом docker compose:
//
//	go run ./cmd/seed
//	go run ./cmd/seed -users 100 -companies 20 -tasks 500
//
// Пользователи: user1 … userN, пароль у всех password123.
// Повторный запуск не ломается: уже созданные пользователи просто входят,
// а компании, задачи и сообщения добавляются ещё раз.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strings"
	"time"
)

// адрес приложения — из APP_PORT в backend/.env
var baseURL string

// пароль всех тестовых пользователей
const password = "password123"

var (
	firstNames = []string{"Анна", "Борис", "Вера", "Глеб", "Дарья", "Егор", "Жанна", "Иван", "Ксения", "Лев", "Мария", "Никита", "Ольга", "Павел", "Рита", "Сергей", "Таня", "Фёдор", "Юлия", "Ян"}
	lastNames  = []string{"Иванов", "Петров", "Смирнов", "Кузнецов", "Попов", "Васильев", "Соколов", "Михайлов", "Новиков", "Фёдоров"}
	companies  = []string{"Рога и копыта", "Северный ветер", "Пиксель", "Кофе и код", "Зелёный лист", "Альфа", "Вектор", "Маяк", "Орбита", "Сфера"}
	verbs      = []string{"Подготовить", "Проверить", "Согласовать", "Обновить", "Переписать", "Починить", "Собрать", "Отправить", "Обсудить", "Запустить"}
	objects    = []string{"отчёт за квартал", "дизайн главной", "договор с поставщиком", "план релиза", "презентацию", "сайт", "базу клиентов", "бюджет", "документацию", "рассылку"}
	phrases    = []string{"Привет! Как продвигается?", "Сделал, посмотрите.", "Нужно ещё пару дней.", "Отлично, спасибо!", "Давайте созвонимся завтра.", "Есть вопросы по задаче.", "Готово, можно закрывать.", "Посмотрю после обеда.", "Согласен.", "Добавил комментарии в документ.", "Кто возьмёт это на себя?", "Перенесём на следующую неделю."}
	statuses   = []string{"new", "in_progress", "done"}
)

func main() {
	// сколько чего создать
	usersCount := flag.Int("users", 50, "сколько пользователей")
	companiesCount := flag.Int("companies", 10, "сколько компаний")
	membersCount := flag.Int("members", 20, "сколько участников в компании, включая владельца")
	tasksCount := flag.Int("tasks", 200, "сколько задач в компании")
	messagesCount := flag.Int("messages", 300, "сколько сообщений в общем чате компании")
	taskMessagesCount := flag.Int("task-messages", 30, "сколько сообщений в каждой из первых 20 задач компании")
	personalCount := flag.Int("personal", 30, "сколько личных задач у пользователя")
	directCount := flag.Int("direct", 3, "скольким людям пишет каждый пользователь")
	directMessagesCount := flag.Int("direct-messages", 20, "сколько сообщений в каждой личной переписке")
	flag.Parse()

	// 127.0.0.1, а не localhost: localhost может уйти в IPv6,
	// а прокси Docker Desktop на Windows по нему иногда не отвечает
	baseURL = "http://127.0.0.1:" + envValue("APP_PORT")

	// ждём сервер до 30 секунд: при запуске с нуля он может перезапуститься,
	// пока база заканчивает первичную настройку
	for attempt := 1; attempt <= 30; attempt++ {
		resp, err := http.Get(baseURL + "/me")
		if err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(time.Second)
	}

	// пользователи; у каждого второго — аватар
	log.Printf("пользователи: %d", *usersCount)
	users := []*client{}
	for i := 1; i <= *usersCount; i++ {
		c := registerOrLogin(i)
		if i%2 == 0 {
			c.upload("PUT", "/me/avatar", "", "avatar.png", "image/png", avatarPicture())
		}
		users = append(users, c)
	}

	// личные переписки: каждый пишет нескольким случайным людям, те отвечают
	log.Printf("личные сообщения: каждый пишет %d людям", *directCount)
	for _, c := range users {
		for _, other := range rand.Perm(len(users))[:min(*directCount, len(users))] {
			if users[other] == c {
				continue
			}
			for i := 0; i < *directMessagesCount; i++ {
				// по очереди: то я, то собеседник
				from, to := c, users[other]
				if i%2 == 1 {
					from, to = to, from
				}
				send(from, fmt.Sprintf("/profiles/%d/messages", to.profileID), i)
			}
		}
	}

	// личные задачи с перепиской в части из них
	log.Printf("личные задачи: по %d у каждого", *personalCount)
	for _, c := range users {
		for i := 0; i < *personalCount; i++ {
			task := c.do("POST", "/me/tasks", map[string]any{"title": taskTitle(), "description": "Личная задача"})
			c.do("PUT", fmt.Sprintf("/personal-tasks/%d", id(task)), map[string]any{"status": pick(statuses)})
			if i < 3 {
				for j := 0; j < 5; j++ {
					c.do("POST", fmt.Sprintf("/personal-tasks/%d/messages", id(task)), map[string]any{"text": pick(phrases)})
				}
			}
		}
	}

	for n := 0; n < *companiesCount; n++ {
		// компания; владелец — по очереди разные пользователи
		owner := users[n%len(users)]
		name := companies[n%len(companies)]
		if n >= len(companies) {
			name = fmt.Sprintf("%s %d", name, n/len(companies)+1)
		}
		company := owner.do("POST", "/companies", map[string]any{"name": name})
		companyID := id(company)
		log.Printf("компания %q: участники, задачи, сообщения", name)

		// участники вступают по коду компании; каждый пятый — админ
		members := []*client{owner}
		for _, c := range rand.Perm(len(users)) {
			if len(members) >= *membersCount {
				break
			}
			if users[c] == owner {
				continue
			}
			users[c].do("POST", "/companies/join", map[string]any{"code": company["join_code"]})
			if len(members)%5 == 0 {
				owner.do("PUT", fmt.Sprintf("/companies/%d/members/%d", companyID, users[c].profileID), map[string]any{"role": "admin"})
			}
			members = append(members, users[c])
		}

		// задачи компании
		taskIDs := []int64{}
		for i := 0; i < *tasksCount; i++ {
			author := pick(members)
			responsible := pick(members)
			task := author.do("POST", fmt.Sprintf("/companies/%d/tasks", companyID), map[string]any{
				"title":          taskTitle(),
				"description":    "Описание задачи: что сделать и к какому сроку.",
				"responsible_id": responsible.profileID,
			})
			author.do("PUT", fmt.Sprintf("/company-tasks/%d", id(task)), map[string]any{"status": pick(statuses)})
			taskIDs = append(taskIDs, id(task))
		}

		// переписка в первых задачах; иногда с картинкой
		for _, taskID := range taskIDs[:min(20, len(taskIDs))] {
			path := fmt.Sprintf("/company-tasks/%d/messages", taskID)
			for i := 0; i < *taskMessagesCount; i++ {
				send(pick(members), path, i)
			}
		}

		// общий чат компании
		path := fmt.Sprintf("/companies/%d/messages", companyID)
		for i := 0; i < *messagesCount; i++ {
			send(pick(members), path, i)
		}
	}

	log.Printf("готово: войти можно как user1 … user%d, пароль %s", *usersCount, password)
}

// Регистрирует пользователя userN; уже есть — входит.
func registerOrLogin(n int) *client {
	c := &client{}
	login := fmt.Sprintf("user%d", n)
	name := fmt.Sprintf("%s %s", firstNames[n%len(firstNames)], lastNames[n%len(lastNames)])

	// регистрируемся; логин занят — значит, пользователь остался с прошлого запуска
	status, _ := c.request("POST", "/register", map[string]any{"login": login, "password": password, "display_name": name})
	if status == http.StatusConflict {
		c.do("POST", "/login", map[string]any{"login": login, "password": password})
	} else if status >= 400 {
		log.Fatalf("регистрация %s: код %d", login, status)
	}

	// запоминаем id профиля — по нему пользователя назначают ответственным
	c.profileID = id(c.do("GET", "/me/profile", nil))
	return c
}

// Отправляет сообщение; каждое 25-е — с картинкой.
func send(c *client, path string, i int) {
	if i%25 == 24 {
		c.upload("POST", path, pick(phrases), "картинка.png", "image/png", avatarPicture())
		return
	}
	c.do("POST", path, map[string]any{"text": pick(phrases)})
}

// client — пользователь API со своей кукой сессии.
type client struct {
	session   string
	profileID int64
}

// Отправляет JSON-запрос; ошибка — программа останавливается.
func (c *client) do(method, path string, body any) map[string]any {
	status, result := c.request(method, path, body)
	if status >= 400 {
		log.Fatalf("%s %s: код %d %v", method, path, status, result)
	}
	return result
}

// Отправляет JSON-запрос и возвращает код и тело ответа.
func (c *client) request(method, path string, body any) (int, map[string]any) {
	// собираем тело запроса
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, baseURL+path, reader)
	req.Header.Set("Content-Type", "application/json")

	return c.send(req)
}

// Отправляет форму с полем text и файлом; ошибка — программа останавливается.
func (c *client) upload(method, path, text, fileName, contentType string, content []byte) {
	// собираем форму: поле text и поле file
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("text", text)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, fileName))
	header.Set("Content-Type", contentType)
	part, _ := form.CreatePart(header)
	part.Write(content)
	form.Close()

	req, _ := http.NewRequest(method, baseURL+path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())

	status, result := c.send(req)
	if status >= 400 {
		log.Fatalf("%s %s: код %d %v", method, path, status, result)
	}
}

// Отправляет готовый запрос с кукой сессии, запоминает новую куку и разбирает ответ.
func (c *client) send(req *http.Request) (int, map[string]any) {
	// прикладываем куку сессии
	if c.session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("сервер недоступен (запущен ли docker compose?): %v", err)
	}
	defer resp.Body.Close()

	// запоминаем куку, если сервер её прислал
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "session" {
			c.session = cookie.Value
		}
	}

	// разбираем тело; списки нам не нужны
	result := map[string]any{}
	json.NewDecoder(resp.Body).Decode(&result)
	return resp.StatusCode, result
}

// Картинка 64×64 случайного цвета.
func avatarPicture() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	fill := color.RGBA{uint8(rand.Intn(200)), uint8(rand.Intn(200)), uint8(rand.Intn(200)), 255}
	for x := 0; x < 64; x++ {
		for y := 0; y < 64; y++ {
			img.Set(x, y, fill)
		}
	}

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// Название задачи из случайных слов.
func taskTitle() string {
	return pick(verbs) + " " + pick(objects)
}

// Случайный элемент списка.
func pick[T any](list []T) T {
	return list[rand.Intn(len(list))]
}

// id из ответа сервера.
func id(body map[string]any) int64 {
	return int64(body["id"].(float64))
}

// Читает настройку из backend/.env.
func envValue(key string) string {
	data, err := os.ReadFile(".env")
	if err != nil {
		log.Fatal("нет backend/.env — запускайте из папки backend")
	}

	// ищем строку КЛЮЧ=...
	for _, line := range strings.Split(string(data), "\n") {
		value, found := strings.CutPrefix(strings.TrimSpace(line), key+"=")
		if found {
			return value
		}
	}

	log.Fatalf("в backend/.env нет %s", key)
	return ""
}
