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
	companyhandler "backend/internal/company/handler"
	companymigrations "backend/internal/company/migrations"
	companyrepository "backend/internal/company/repository"
	companyservice "backend/internal/company/service"
	filehandler "backend/internal/file/handler"
	filemigrations "backend/internal/file/migrations"
	filerepository "backend/internal/file/repository"
	fileservice "backend/internal/file/service"
	"backend/internal/file/storage"
	notehandler "backend/internal/note/handler"
	notemigrations "backend/internal/note/migrations"
	noterepository "backend/internal/note/repository"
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

	time.Local = time.UTC

	dsn := env("DATABASE_URL")
	addr := env("ADDR")
	frontend := env("FRONTEND_ORIGIN")

	pageSize, err := strconv.Atoi(env("PAGE_SIZE"))
	if err != nil || pageSize < 1 {
		log.Fatalf("неверный PAGE_SIZE: %s", env("PAGE_SIZE"))
	}
	platform.PageSize = pageSize

	maxUploadMB, err := strconv.Atoi(env("MAX_UPLOAD_MB"))
	if err != nil || maxUploadMB < 1 {
		log.Fatalf("неверный MAX_UPLOAD_MB: %s", env("MAX_UPLOAD_MB"))
	}

	sharedDB := openDB(dsn, "public")
	defer sharedDB.Close()

	modules := []struct {
		name       string
		migrations embed.FS
	}{
		{"users", usermigrations.FS},
		{"companies", companymigrations.FS},
		{"tasks", taskmigrations.FS},
		{"files", filemigrations.FS},
		{"notes", notemigrations.FS},
		{"chats", chatmigrations.FS},
	}
	for _, m := range modules {
		err := platform.Migrate(sharedDB, m.name, m.migrations)
		if err != nil {
			log.Fatalf("миграции %s: %v", m.name, err)
		}
	}

	userDB := openDB(dsn, "users")
	defer userDB.Close()
	companyDB := openDB(dsn, "companies")
	defer companyDB.Close()
	taskDB := openDB(dsn, "tasks")
	defer taskDB.Close()
	noteDB := openDB(dsn, "notes")
	defer noteDB.Close()
	chatDB := openDB(dsn, "chats")
	defer chatDB.Close()
	fileDB := openDB(dsn, "files")
	defer fileDB.Close()

	fileStorage := storage.NewS3(
		env("S3_ENDPOINT"),
		env("S3_PUBLIC_URL"),
		env("S3_ACCESS_KEY"),
		env("S3_SECRET_KEY"),
		env("S3_BUCKET"),
		env("S3_USE_SSL") == "true",
	)

	quotaMB, err := strconv.Atoi(env("STORAGE_QUOTA_MB"))
	if err != nil || quotaMB < 1 {
		log.Fatalf("неверный STORAGE_QUOTA_MB: %s", env("STORAGE_QUOTA_MB"))
	}
	fileRepo := filerepository.NewFileRepo(fileDB)
	fileService := fileservice.NewFileService(fileRepo, fileStorage, int64(quotaMB)<<20, int64(maxUploadMB)<<20)
	fileHandler := filehandler.NewFileHandler(fileService)

	accountRepo := repository.NewAccountRepo(userDB)
	profileRepo := repository.NewProfileRepo(userDB)
	sessionRepo := repository.NewSessionRepo(userDB)

	userService := service.NewUserService(accountRepo, profileRepo, sessionRepo, fileService)
	userHandler := userhandler.NewUserHandler(userService)

	companyRepo := companyrepository.NewCompanyRepo(companyDB)
	memberRepo := companyrepository.NewMemberRepo(companyDB)
	companyService := companyservice.NewCompanyService(companyRepo, memberRepo, userService)
	companyHandler := companyhandler.NewCompanyHandler(companyService)

	companyTaskRepo := taskrepository.NewCompanyTaskRepo(taskDB)
	personalTaskRepo := taskrepository.NewPersonalTaskRepo(taskDB)
	taskService := taskservice.NewTaskService(companyTaskRepo, personalTaskRepo, companyService)
	taskHandler := taskhandler.NewTaskHandler(taskService)

	noteRepo := noterepository.NewNoteRepo(noteDB, fileStorage, fileService)
	if err := noteRepo.MigrateObjects(); err != nil {
		log.Fatalf("перенос заметок в S3: %v", err)
	}
	noteHandler := notehandler.NewNoteHandler(noteRepo)

	companyTaskMessageRepo := chatrepository.NewCompanyTaskMessageRepo(chatDB)
	companyMessageRepo := chatrepository.NewCompanyMessageRepo(chatDB)
	directMessageRepo := chatrepository.NewDirectMessageRepo(chatDB)
	chatService := chatservice.NewChatService(
		companyTaskMessageRepo,
		companyMessageRepo,
		directMessageRepo,
		taskService,
		companyService,
		userService,
		fileService,
	)
	chatHandler := chathandler.NewChatHandler(chatService)

	userService.OnProfileDelete(companyService, taskService, chatService, noteRepo)
	companyService.OnCompanyDelete(taskService, chatService)
	taskService.OnTaskDelete(chatService)

	cleanupInterval, err := time.ParseDuration(env("CLEANUP_INTERVAL"))
	if err != nil || cleanupInterval <= 0 {
		log.Fatalf("неверный CLEANUP_INTERVAL: %s", env("CLEANUP_INTERVAL"))
	}

	requireAuth := userHandler.RequireAuth

	mux := http.NewServeMux()

	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)
	mux.HandleFunc("POST /logout", userHandler.Logout)
	mux.HandleFunc("GET /profiles", userHandler.ListProfiles)
	mux.HandleFunc("GET /profiles/{id}", userHandler.GetProfile)
	mux.HandleFunc("GET /profiles/{id}/avatar", userHandler.GetAvatar)

	mux.HandleFunc("GET /me", requireAuth(userHandler.GetAccount))
	mux.HandleFunc("PUT /me", requireAuth(userHandler.ChangeLogin))
	mux.HandleFunc("DELETE /me", requireAuth(userHandler.DeleteAccount))
	mux.HandleFunc("PUT /me/password", requireAuth(userHandler.ChangePassword))
	mux.HandleFunc("POST /me/secret-code", requireAuth(userHandler.RegenerateSecretCode))
	mux.HandleFunc("GET /me/profile", requireAuth(userHandler.GetMyProfile))
	mux.HandleFunc("POST /me/uploads", requireAuth(fileHandler.PrepareUpload))
	mux.HandleFunc("GET /me/storage", requireAuth(fileHandler.GetStorage))
	mux.HandleFunc("GET /profiles/by-code", requireAuth(userHandler.GetProfileBySecretCode))
	mux.HandleFunc("PUT /me/avatar", requireAuth(userHandler.SetAvatar))
	mux.HandleFunc("DELETE /me/avatar", requireAuth(userHandler.DeleteAvatar))
	mux.HandleFunc("PUT /me/profile", requireAuth(userHandler.UpdateProfile))
	mux.HandleFunc("GET /me/sessions", requireAuth(userHandler.ListSessions))
	mux.HandleFunc("DELETE /me/sessions/{id}", requireAuth(userHandler.EndSession))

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

	mux.HandleFunc("POST /companies/{id}/tasks", requireAuth(taskHandler.CreateCompanyTask))
	mux.HandleFunc("GET /companies/{id}/tasks", requireAuth(taskHandler.ListCompanyTasks))
	mux.HandleFunc("GET /company-tasks/{id}", requireAuth(taskHandler.GetCompanyTask))
	mux.HandleFunc("PUT /company-tasks/{id}", requireAuth(taskHandler.UpdateCompanyTask))
	mux.HandleFunc("PUT /company-tasks/{id}/responsible", requireAuth(taskHandler.ChangeResponsible))
	mux.HandleFunc("DELETE /company-tasks/{id}", requireAuth(taskHandler.DeleteCompanyTask))

	mux.HandleFunc("POST /me/tasks", requireAuth(taskHandler.CreatePersonalTask))
	mux.HandleFunc("GET /me/tasks", requireAuth(taskHandler.ListPersonalTasks))
	mux.HandleFunc("GET /personal-tasks/{id}", requireAuth(taskHandler.GetPersonalTask))
	mux.HandleFunc("PUT /personal-tasks/{id}", requireAuth(taskHandler.UpdatePersonalTask))
	mux.HandleFunc("DELETE /personal-tasks/{id}", requireAuth(taskHandler.DeletePersonalTask))

	mux.HandleFunc("GET /me/notes", requireAuth(noteHandler.List))
	mux.HandleFunc("POST /me/notes", requireAuth(noteHandler.Create))
	mux.HandleFunc("POST /me/notes/upload", requireAuth(noteHandler.Upload))
	mux.HandleFunc("GET /me/notes/{id}/file", requireAuth(noteHandler.Download))
	mux.HandleFunc("GET /me/notes/trash", requireAuth(noteHandler.Trash))
	mux.HandleFunc("POST /me/notes/restore", requireAuth(noteHandler.Apply(noterepository.Restore)))
	mux.HandleFunc("POST /me/notes/purge", requireAuth(noteHandler.Apply(noterepository.Purge)))
	mux.HandleFunc("GET /me/notes/{id}", requireAuth(noteHandler.Get))
	mux.HandleFunc("PUT /me/notes/{id}", requireAuth(noteHandler.Update))
	mux.HandleFunc("DELETE /me/notes/{id}", requireAuth(noteHandler.Delete))
	mux.HandleFunc("GET /me/note-folders", requireAuth(noteHandler.Folders))
	mux.HandleFunc("POST /me/note-folders", requireAuth(noteHandler.CreateFolder))
	mux.HandleFunc("PUT /me/note-folders/{id}", requireAuth(noteHandler.RenameFolder))
	mux.HandleFunc("POST /me/notes/move", requireAuth(noteHandler.Apply(noterepository.Move)))
	mux.HandleFunc("POST /me/notes/copy", requireAuth(noteHandler.Apply(noterepository.Copy)))
	mux.HandleFunc("POST /me/notes/delete", requireAuth(noteHandler.Apply(noterepository.Delete)))

	mux.HandleFunc("GET /me/chats", requireAuth(chatHandler.ListChats))
	mux.HandleFunc("GET /company-tasks/{id}/messages", requireAuth(chatHandler.ListCompanyTaskMessages))
	mux.HandleFunc("POST /company-tasks/{id}/messages", requireAuth(chatHandler.SendCompanyTaskMessage))
	mux.HandleFunc("GET /companies/{id}/messages", requireAuth(chatHandler.ListCompanyMessages))
	mux.HandleFunc("POST /companies/{id}/messages", requireAuth(chatHandler.SendCompanyMessage))

	mux.HandleFunc("GET /company-tasks/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetCompanyTaskMessageFile))
	mux.HandleFunc("GET /companies/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetCompanyMessageFile))

	mux.HandleFunc("GET /profiles/{id}/messages", requireAuth(chatHandler.ListDirectMessages))
	mux.HandleFunc("POST /profiles/{id}/messages", requireAuth(chatHandler.SendDirectMessage))
	mux.HandleFunc("GET /profiles/{id}/messages/{messageId}/file", requireAuth(chatHandler.GetDirectMessageFile))

	handler := platform.LogRequests(platform.CORS(frontend, platform.LimitBody(mux)))
	server := &http.Server{Addr: addr, Handler: handler}

	go func() {
		log.Printf("listening on %s", addr)
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go platform.RunPeriodic(stop, cleanupInterval,
		userService.Cleanup, companyService.Cleanup, taskService.Cleanup,
		chatService.Cleanup, noteRepo.Cleanup, fileService.Cleanup,
	)
	<-stop.Done()

	log.Printf("останавливаемся")
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	err = server.Shutdown(shutdown)
	if err != nil {
		log.Printf("остановка: %v", err)
	}
}

func openDB(dsn, schema string) *sql.DB {

	db, err := sql.Open("pgx", dsn+"&search_path="+schema)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	return db
}

func env(key string) string {
	value := os.Getenv(key)

	if value == "" {
		log.Fatalf("не задана переменная окружения %s — проверьте backend/.env", key)
	}

	return value
}
