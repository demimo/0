package service

import (
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	fileservice "backend/internal/file/service"
	"backend/internal/user/repository"
)

type UserService struct {
	accountRepo *repository.AccountRepo
	profileRepo *repository.ProfileRepo
	sessionRepo *repository.SessionRepo
	fileService *fileservice.FileService
	profileData []ProfileData

	failedLogins   map[string]*failedLogin
	failedLoginsMu sync.Mutex
}

type failedLogin struct {
	count int
	since time.Time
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

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func passwordMatches(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func normalizeLogin(login string) string {
	trimmed := strings.TrimSpace(login)
	return strings.ToLower(trimmed)
}
