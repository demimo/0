// uicheck — проверка интерфейса в настоящем браузере (Chrome без окна).
//
// Что делает:
//  1. раздаёт собранный фронтенд (frontend/build/web) на порту из FRONTEND_ORIGIN;
//  2. через API создаёт пользователя и компанию с 50 сообщениями, каждое пятое — картинка;
//  3. открывает приложение, заходит в чат компании;
//  4. листает переписку колесом мыши вверх до первого сообщения и обратно вниз;
//  5. сохраняет снимки экрана по шагам в uicheck/screenshots — их смотрят глазами.
//
// Перед запуском:
//
//	cd backend && docker compose up -d          — бэкенд
//	cd frontend && flutter build web            — свежая сборка фронтенда
//
// Запуск из корня проекта:
//
//	cd uicheck && go run .
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

func main() {
	// настройки берём из backend/.env — те же, с которыми запущен бэкенд
	env := readEnv("../backend/.env")
	api := "http://localhost:" + env["APP_PORT"]
	app := env["FRONTEND_ORIGIN"]

	// папка для снимков: каждый запуск — с чистого листа
	dir := "screenshots"
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)

	// раздаём собранный фронтенд на том адресе, который бэкенд разрешил в CORS
	serveFrontend(app)

	// наполняем переписку
	cookie, companyName := seed(api)
	log.Printf("создана компания «%s» с 50 сообщениями", companyName)

	// листаем в браузере и снимаем экран
	browse(app, dir, cookie)

	abs, _ := filepath.Abs(dir)
	log.Printf("готово, снимки в %s", abs)
}

// ---------- подготовка ----------

// readEnv читает .env: строки КЛЮЧ=значение, пустые и с # пропускаются.
func readEnv(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("нет %s — скопируйте .env.example в .env", path)
	}

	env := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if found {
			env[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return env
}

// serveFrontend раздаёт frontend/build/web на порту из адреса фронтенда.
func serveFrontend(app string) {
	dir := "../frontend/build/web"
	_, err := os.Stat(filepath.Join(dir, "index.html"))
	if err != nil {
		log.Fatal("нет сборки фронтенда — выполните в папке frontend: flutter build web")
	}

	u, _ := url.Parse(app)
	listener, err := net.Listen("tcp", ":"+u.Port())
	if err != nil {
		log.Fatalf("порт %s занят — остановите flutter run или другой сервер на нём", u.Port())
	}
	go http.Serve(listener, http.FileServer(http.Dir(dir)))
}

// seed создаёт пользователя и компанию с 50 сообщениями; каждое пятое — картинка.
// Возвращает куку сессии и название компании.
func seed(api string) (string, string) {
	// регистрируем пользователя и берём его куку
	login := fmt.Sprintf("uicheck%d", time.Now().UnixNano())
	resp := postJSON(api+"/register", "", map[string]string{
		"login": login, "password": "secret123", "display_name": "Проверка интерфейса",
	})
	cookie := ""
	for _, c := range resp.Cookies() {
		if c.Name == "session" {
			cookie = c.Value
		}
	}

	// создаём компанию
	name := "Проверка прокрутки"
	resp = postJSON(api+"/companies", cookie, map[string]string{"name": name})
	var company map[string]any
	json.NewDecoder(resp.Body).Decode(&company)
	messages := fmt.Sprintf("%s/companies/%d/messages", api, int64(company["id"].(float64)))

	// пишем сообщения
	for i := 1; i <= 50; i++ {
		if i%5 == 0 {
			sendImage(messages, cookie, i)
		} else {
			postJSON(messages, cookie, map[string]string{"text": fmt.Sprintf("Сообщение номер %d", i)})
		}
	}

	return cookie, name
}

func postJSON(url, cookie string, body any) *http.Response {
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("бэкенд недоступен (запущен ли docker compose?): %v", err)
	}
	if resp.StatusCode >= 400 {
		log.Fatalf("%s: %s", url, resp.Status)
	}
	return resp
}

// sendImage отправляет сообщение с картинкой 800×600 — у каждой свой цвет.
func sendImage(url, cookie string, n int) {
	// рисуем картинку
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for x := 0; x < 800; x++ {
		for y := 0; y < 600; y++ {
			img.Set(x, y, color.RGBA{uint8(n * 20), uint8(x / 4), uint8(y / 3), 255})
		}
	}
	var pngData bytes.Buffer
	png.Encode(&pngData, img)

	// собираем форму: текст и файл с типом image/png
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("text", fmt.Sprintf("Картинка номер %d", n))
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="pic%d.png"`, n))
	header.Set("Content-Type", "image/png")
	part, _ := form.CreatePart(header)
	io.Copy(part, &pngData)
	form.Close()

	// отправляем
	req, _ := http.NewRequest("POST", url, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		log.Fatalf("не отправилась картинка %d: %v", n, err)
	}
}

// ---------- браузер ----------

// browse открывает чат компании, листает его и снимает экран по шагам.
//
// Интерфейс Flutter рисуется на холсте, кнопок в HTML нет — поэтому нажимаем
// по координатам. Окно всегда 1280×900, координаты подобраны под него.
func browse(app, dir, cookie string) {
	// Chrome без окна
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.WindowSize(1280, 900))
	alloc, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
	ctx, cancel := chromedp.NewContext(alloc, chromedp.WithErrorf(func(string, ...any) {}))
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	err := chromedp.Run(ctx,
		// входим без формы: кладём куку сессии
		network.SetCookie("session", cookie).WithDomain("localhost").WithPath("/"),
		chromedp.Navigate(app),
		chromedp.Sleep(6*time.Second),
		shot(dir, "01-start"),

		// первое событие мыши после загрузки Flutter иногда пропускает —
		// водим мышью по пустому месту, чтобы он «увидел» указатель
		click(700, 600),
		chromedp.Sleep(500*time.Millisecond),

		// «Компании» в боковой панели → компания → вкладка «Чат»
		click(36, 110),
		chromedp.Sleep(2*time.Second),
		shot(dir, "02-companies"),
		click(490, 143),
		chromedp.Sleep(3*time.Second),
		click(672, 80),
		chromedp.Sleep(6*time.Second),
		shot(dir, "03-chat-bottom"),

		// вверх по шагам — список должен уходить вверх, без отскоков вниз
		wheel(-400, 3), chromedp.Sleep(400*time.Millisecond), shot(dir, "04-up-03"),
		wheel(-400, 4), chromedp.Sleep(400*time.Millisecond), shot(dir, "05-up-07"),
		wheel(-400, 6), chromedp.Sleep(400*time.Millisecond), shot(dir, "06-up-13"),
		wheel(-400, 47), chromedp.Sleep(3*time.Second), shot(dir, "07-top"),

		// вниз по шагам — должен дойти до последнего сообщения
		wheel(400, 5), chromedp.Sleep(400*time.Millisecond), shot(dir, "08-down-05"),
		wheel(400, 5), chromedp.Sleep(400*time.Millisecond), shot(dir, "09-down-10"),
		wheel(400, 50), chromedp.Sleep(2*time.Second), shot(dir, "10-bottom"),
	)
	if err != nil {
		log.Fatal(err)
	}
}

// shot снимает видимую часть окна.
// Не FullScreenshot: он меняет размер окна, и страница от этого перестраивается.
func shot(dir, name string) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		var buf []byte
		err := chromedp.CaptureScreenshot(&buf).Do(ctx)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name+".png"), buf, 0o644)
	})
}

// click нажимает мышью в точку. Flutter нужно сначала навести мышь и
// дать паузу между нажатием и отпусканием — иначе нажатие не засчитывается.
func click(x, y float64) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		err := input.DispatchMouseEvent(input.MouseMoved, x, y).Do(ctx)
		if err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)

		err = input.DispatchMouseEvent(input.MousePressed, x, y).WithButton(input.Left).WithClickCount(1).Do(ctx)
		if err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)

		return input.DispatchMouseEvent(input.MouseReleased, x, y).WithButton(input.Left).WithClickCount(1).Do(ctx)
	})
}

// wheel крутит колесо мыши над перепиской: dy < 0 — вверх, > 0 — вниз.
func wheel(dy float64, times int) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		// колесо крутит то, над чем мышь, — наводим на переписку
		err := input.DispatchMouseEvent(input.MouseMoved, 700, 400).Do(ctx)
		if err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)

		for i := 0; i < times; i++ {
			err = input.DispatchMouseEvent(input.MouseWheel, 700, 400).WithDeltaX(0).WithDeltaY(dy).Do(ctx)
			if err != nil {
				return err
			}
			time.Sleep(80 * time.Millisecond)
		}
		return nil
	})
}
