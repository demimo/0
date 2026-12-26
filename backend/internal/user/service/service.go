package service

import (
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	fileservice "backend/internal/file/service"
	"backend/internal/user/repository"
)

// UserService — вся логика модуля user: вход, аккаунт, профиль, сессии.
type UserService struct {
	accountRepo *repository.AccountRepo
	profileRepo *repository.ProfileRepo
	sessionRepo *repository.SessionRepo
	fileService *fileservice.FileService // хранение картинок аватаров

	// неудачные попытки входа по логину — от подбора пароля; хранятся в памяти
	// и сбрасываются при перезапуске сервера
	failedLogins   map[string]*failedLogin
	failedLoginsMu sync.Mutex // запросы идут одновременно — к карте по очереди
}

// failedLogin — неудачные попытки входа под одним логином.
type failedLogin struct {
	count int       // сколько подряд
	since time.Time // когда была первая из них
}

func NewUserService(
	accountRepo *repository.AccountRepo,
	profileRepo *repository.ProfileRepo,
	sessionRepo *repository.SessionRepo,
	fileService *fileservice.FileService,
) *UserService {
	return &UserService{
		accountRepo:  accountRepo,
		profileRepo:  profileRepo,
		sessionRepo:  sessionRepo,
		fileService:  fileService,
		failedLogins: map[string]*failedLogin{},
	}
}

// Возвращает bcrypt-хеш пароля.
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// Сообщает, подходит ли пароль к хешу.
func passwordMatches(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Убирает пробелы по краям и переводит логин в нижний регистр.
func normalizeLogin(login string) string {
	trimmed := strings.TrimSpace(login)
	return strings.ToLower(trimmed)
}
