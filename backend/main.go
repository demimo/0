package main

import (
	"context"
	"database/sql"
	"embed"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	chathandler "backend/internal/chat/handler"
	chatmigrations "backend/internal/chat/migrations"
	chatrepository "backend/internal/chat/repository"
	chatservice "backend/internal/chat/service"
	"backend/internal/cleanup"
	companyhandler "backend/internal/company/handler"
	companymigrations "backend/internal/company/migrations"
	companyrepository "backend/internal/company/repository"
	companyservice "backend/internal/company/service"
	filehandler "backend/internal/file/handler"
	filemigrations "backend/internal/file/migrations"
	filerepository "backend/internal/file/repository"
	fileservice "backend/internal/file/service"
	"backend/internal/file/storage"
	"backend/internal/platform"
	taskhandler "backend/internal/task/handler"
	taskmigrations "backend/internal/task/migrations"
	taskrepository "backend/internal/task/repository"
	taskservice "backend/internal/task/service"
	userhandler "backend/internal/user/handler"
	usermigrations "backend/internal/user/migrations"
	"backend/internal/user/repository"
	"backend/internal/user/service"
)

func main() {
	// все даты на сервере в UTC, независимо от часового пояса машины
	time.Local = time.UTC

	// читаем настройки из окружения; все они задаются в backend/.env
	dsn := env("DATABASE_URL")
	addr := env("ADDR")
	frontend := env("FRONTEND_ORIGIN")

	// сколько задач и сообщений отдавать за раз
	pageSize, err := strconv.Atoi(env("PAGE_SIZE"))
	if err != nil || pageSize < 1 {
		log.Fatalf("неверный PAGE_SIZE: %s", env("PAGE_SIZE"))
	}
	platform.PageSize = pageSize

	// самый большой файл, который можно прислать, в мегабайтах
	maxUploadMB, err := strconv.Atoi(env("MAX_UPLOAD_MB"))
	if err != nil || maxUploadMB < 1 {
		log.Fatalf("неверный MAX_UPLOAD_MB: %s", env("MAX_UPLOAD_MB"))
	}

	// общее подключение без схемы модуля: им накатываются миграции и работает
	// фоновая чистка — в её запросах схема указана у каждой таблицы
	sharedDB := openDB(dsn, "public")
	defer sharedDB.Close()

	// накатываем изменения схем всех модулей, которых ещё нет в базе
	modules := []struct {
		name       string
		migrations embed.FS
	}{
		{"users", usermigrations.FS},
		{"companies", companymigrations.FS},
		{"tasks", taskmigrations.FS},
		{"files", filemigrations.FS},
		{"chats", chatmigrations.FS},
	}
	for _, m := range modules {
		err := platform.Migrate(sharedDB, m.name, m.migrations)
		if err != nil {
			log.Fatalf("миграции %s: %v", m.name, err)
		}
	}

	// у каждого модуля своя схема в одной базе
	userDB := openDB(dsn, "users")
	defer userDB.Close()
	companyDB := openDB(dsn, "companies")
	defer companyDB.Close()
	taskDB := openDB(dsn, "tasks")
	defer taskDB.Close()
	chatDB := openDB(dsn, "chats")
	defer chatDB.Close()
	fileDB := openDB(dsn, "files")
	defer fileDB.Close()

	// хранение файлов: байты в S3 (локально SeaweedFS, на сервере — S3 Beget),
	// сведения о файлах — в схеме files
	fileStorage := storage.NewS3(
		env("S3_ENDPOINT"),
		env("S3_ACCESS_KEY"),
		env("S3_SECRET_KEY"),
		env("S3_BUCKET"),
		env("S3_USE_SSL") == "true",
	)
	// место на пользователя: все его файлы вместе с аватаром
	quotaMB, err := strconv.Atoi(env("STORAGE_QUOTA_MB"))
	if err != nil || quotaMB < 1 {
		log.Fatalf("неверный STORAGE_QUOTA_MB: %s", env("STORAGE_QUOTA_MB"))
	}
	fileRepo := filerepository.NewFileRepo(fileDB)
	fileService := fileservice.NewFileService(fileRepo, fileStorage, int64(quotaMB)<<20)
	fileHandler := filehandler.NewFileHandler(fileService)

	// модуль user: репозитории
	accountRepo := repository.NewAccountRepo(userDB)
	profileRepo := repository.NewProfileRepo(userDB)
	sessionRepo := repository.NewSessionRepo(userDB)

	// модуль user: сервис и обработчики
	userService := service.NewUserService(accountRepo, profileRepo, sessionRepo, fileService)
	userHandler := userhandler.NewUserHandler(userService)

	// модуль company: репозитории, сервис и обработчики
	companyRepo := companyrepository.NewCompanyRepo(companyDB)
	memberRepo := companyrepository.NewMemberRepo(companyDB)
	companyService := companyservice.NewCompanyService(companyRepo, memberRepo, userService)
	companyHandler := companyhandler.NewCompanyHandler(companyService)

	// модуль task: репозитории, сервис и обработчики
	companyTaskRepo := taskrepository.NewCompanyTaskRepo(taskDB)
	personalTaskRepo := taskrepository.NewPersonalTaskRepo(taskDB)
	taskService := taskservice.NewTaskService(companyTaskRepo, personalTaskRepo, companyService)
	taskHandler := taskhandler.NewTaskHandler(taskService)

	// модуль chat: репозитории, сервис и обработчики
	companyTaskMessageRepo := chatrepository.NewCompanyTaskMessageRepo(chatDB)
	personalTaskMessageRepo := chatrepository.NewPersonalTaskMessageRepo(chatDB)
	companyMessageRepo := chatrepository.NewCompanyMessageRepo(chatDB)
	directMessageRepo := chatrepository.NewDirectMessageRepo(chatDB)
	chatService := chatservice.NewChatService(
		companyTaskMessageRepo,
		personalTaskMessageRepo,
		companyMessageRepo,
		directMessageRepo,
		taskService,
		companyService,
		userService,
		fileService,
	)
	chatHandler := chathandler.NewChatHandler(chatService)

	// фоновая чистка: удаляет задачи, сообщения и файлы, которые остались
	// от удалённых компаний и задач; интервал — из CLEANUP_INTERVAL, например 24h
	cleanupInterval, err := time.ParseDuration(env("CLEANUP_INTERVAL"))
	if err != nil {
		log.Fatalf("неверный CLEANUP_INTERVAL: %v", err)
	}
	go cleanup.New(sharedDB, fileService).Start(cleanupInterval)

	// requireAuth пускает к обработчику только вошедшего пользователя, иначе 401
	requireAuth := userHandler.RequireAuth

	mux := http.NewServeMux()

	// открытые маршруты: работают без входа
	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)
	mux.HandleFunc("POST /logout", userHandler.Logout)
	mux.HandleFunc("GET /profiles", userHandler.ListProfiles)
	mux.HandleFunc("GET /profiles/{id}", userHandler.GetProfile)
	mux.HandleFunc("GET /profiles/{id}/avatar", userHandler.GetAvatar)

	// закрытые маршруты: только для вошедших
	mux.HandleFunc("GET /me", requireAuth(userHandler.GetAccount))
	mux.HandleFunc("PUT /me", requireAuth(userHandler.ChangeLogin))
	mux.HandleFunc("DELETE /me", requireAuth(userHandler.DeleteAccount))
	mux.HandleFunc("PUT /me/password", requireAuth(userHandler.ChangePassword))
	mux.HandleFunc("POST /me/secret-code", requireAuth(userHandler.RegenerateSecretCode))
	mux.HandleFunc("GET /me/profile", requireAuth(userHandler.GetMyProfile))
	mux.HandleFunc("GET /me/storage", requireAuth(fileHandler.GetStorage))
	mux.HandleFunc("GET /profiles/by-code", requireAuth(userHandler.GetProfileBySecretCode))
	mux.HandleFunc("PUT /me/avatar", requireAuth(userHandler.SetAvatar))
	mux.HandleFunc("DELETE /me/avatar", requireAuth(userHandler.DeleteAvatar))
	mux.HandleFunc("PUT /me/profile", requireAuth(userHandler.UpdateProfile))
	mux.HandleFunc("GET /me/sessions", requireAuth(userHandler.ListSessions))
	mux.HandleFunc("DELETE /me/sessions/{id}", requireAuth(userHandler.EndSession))

	// компании: права по ролям проверяет сервис компаний
	mux.HandleFunc("POST /companies", requireAuth(companyHandler.Create))
	mux.HandleFunc("GET /companies", requireAuth(companyHandler.ListMyCompanies))
	mux.HandleFunc("POST /companies/join", requireAuth(companyHandler.JoinByCompanyCode))
	mux.HandleFunc("GET /companies/{id}", requireAuth(companyHandler.Get))
	mux.HandleFunc("PUT /companies/{id}", requireAuth(companyHandler.Rename))
	mux.HandleFunc("DELETE /companies/{id}", requireAuth(companyHandler.Delete))
	mux.HandleFunc("POST /companies/{id}/join-code", requireAuth(companyHandler.RegenerateJoinCode))
	mux.HandleFunc("POST /companies/{id}/leave", requireAuth(companyHandler.Leave))
	mux.HandleFunc("GET /companies/{id}/members", requireAuth(companyHandler.ListMembers))
	mux.HandleFunc("POST /companies/{id}/members", requireAuth(companyHandler.AddMemberByUserCode))
	mux.HandleFunc("PUT /companies/{id}/members/{profileId}", requireAuth(companyHandler.ChangeRole))
	mux.HandleFunc("DELETE /companies/{id}/members/{profileId}", requireAuth(companyHandler.RemoveMember))
	mux.HandleFunc("POST /companies/{id}/members/{profileId}/transfer-ownership", requireAuth(companyHandler.TransferOwnership))

	// задачи компании: права проверяет сервис задач
	mux.HandleFunc("POST /companies/{id}/tasks", requireAuth(taskHandler.CreateCompanyTask))
	mux.HandleFunc("GET /companies/{id}/tasks", requireAuth(taskHandler.ListCompanyTasks))
	mux.HandleFunc("GET /company-tasks/{id}", requireAuth(taskHandler.GetCompanyTask))
	mux.HandleFunc("PUT /company-tasks/{id}", requireAuth(taskHandler.UpdateCompanyTask))
	mux.HandleFunc("PUT /company-tasks/{id}/responsible", requireAuth(taskHandler.ChangeResponsible))
	mux.HandleFunc("DELETE /company-tasks/{id}", requireAuth(taskHandler.DeleteCompanyTask))

	// личные задачи: только автор
	mux.HandleFunc("POST /me/tasks", requireAuth(taskHandler.CreatePersonalTask))
	mux.HandleFunc("GET /me/tasks", requireAuth(taskHandler.ListPersonalTasks))
	mux.HandleFunc("GET /personal-tasks/{id}", requireAuth(taskHandler.GetPersonalTask))
	mux.HandleFunc("PUT /personal-tasks/{id}", requireAuth(taskHandler.UpdatePersonalTask))
	mux.HandleFunc("DELETE /personal-tasks/{id}", requireAuth(taskHandler.DeletePersonalTask))

	// сообщения: доступ проверяет сервис сообщений через задачи и компании
	mux.HandleFunc("GET /me/chats", requireAuth(chatHandler.ListChats))
	mux.HandleFunc("GET /company-tasks/{id}/messages", requireAuth(chatHandler.ListCompanyTaskMessages))
	mux.HandleFunc("POST /company-tasks/{id}/messages", requireAuth(chatHandler.SendCompanyTaskMessage))
	mux.HandleFunc("GET /personal-tasks/{id}/messages", requireAuth(chatHandler.ListPersonalTaskMessages))
	mux.HandleFunc("POST /personal-tasks/{id}/messages", requireAuth(chatHandler.SendPersonalTaskMessage))
	mux.HandleFunc("GET /companies/{id}/messages", requireAuth(chatHandler.ListCompanyMessages))
	mux.HandleFunc("POST /companies/{id}/messages", requireAuth(chatHandler.SendCompanyMessage))

	// файлы сообщений: скачать может тот, кто видит сообщение
	mux.HandleFunc("GET /company-tasks/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetCompanyTaskMessageFile))
	mux.HandleFunc("GET /personal-tasks/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetPersonalTaskMessageFile))
	mux.HandleFunc("GET /companies/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetCompanyMessageFile))

	// личные сообщения: {id} — профиль собеседника; написать можно любому, кроме себя
	mux.HandleFunc("GET /profiles/{id}/messages", requireAuth(chatHandler.ListDirectMessages))
	mux.HandleFunc("POST /profiles/{id}/messages", requireAuth(chatHandler.SendDirectMessage))
	mux.HandleFunc("GET /profiles/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetDirectMessageFile))

	// обёртки над всеми маршрутами: лог запросов, CORS для фронтенда, лимит размера тела
	handler := platform.LogRequests(platform.CORS(frontend, platform.LimitBody(int64(maxUploadMB)<<20, mux)))
	server := &http.Server{Addr: addr, Handler: handler}

	// запускаем сервер в фоне
	go func() {
		log.Printf("listening on %s", addr)
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// ждём сигнала остановки (Ctrl+C или docker stop) и даём начатым запросам
	// до 10 секунд закончиться, а не обрываем их на середине
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()

	log.Printf("останавливаемся")
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	err = server.Shutdown(shutdown)
	if err != nil {
		log.Printf("остановка: %v", err)
	}
}

// Открывает подключение, в котором видны только таблицы схемы schema.
func openDB(dsn, schema string) *sql.DB {
	// search_path: запросы без префикса схемы идут в схему модуля
	db, err := sql.Open("pgx", dsn+"&search_path="+schema)
	if err != nil {
		log.Fatal(err)
	}

	// проверяем соединение
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	return db
}

// Читает обязательную переменную окружения.
// Не задана — сервер не запускается и пишет, какой переменной не хватает.
func env(key string) string {
	value := os.Getenv(key)

	// переменная не задана — дальше работать нельзя
	if value == "" {
		log.Fatalf("не задана переменная окружения %s — проверьте backend/.env", key)
	}

	return value
}
