package service

import (
	"database/sql"
	"errors"
	"time"

	"backend/internal/platform/random"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// Создаёт аккаунт и профиль и сразу открывает сессию.
func (s *UserService) Register(login, password, displayName, userAgent, ip string) (*models.Account, *models.Profile, *models.Session, error) {
	// хешируем пароль
	hash, err := hashPassword(password)
	if err != nil {
		return nil, nil, nil, err
	}

	// генерируем секретный код
	code, err := random.Token(8)
	if err != nil {
		return nil, nil, nil, err
	}

	// сохраняем аккаунт в бд
	account := &models.Account{
		Login:        normalizeLogin(login),
		PasswordHash: hash,
		SecretCode:   code,
	}
	err = s.accountRepo.Create(account)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil, nil, nil, ErrLoginTaken
	}
	if err != nil {
		return nil, nil, nil, err
	}

	// сохраняем профиль в бд
	profile := &models.Profile{
		AccountID:   account.ID,
		DisplayName: displayName,
	}
	err = s.profileRepo.Create(profile)
	if err != nil {
		// профиль не создался — удаляем аккаунт, чтобы не остался без профиля
		s.accountRepo.Delete(account.ID)
		return nil, nil, nil, err
	}

	// открываем сессию
	sess, err := s.newSession(account.ID, profile.ID, userAgent, ip)
	if err != nil {
		return nil, nil, nil, err
	}

	return account, profile, sess, nil
}

// Проверяет логин и пароль и открывает новую сессию.
// После 5 неудачных попыток подряд вход под этим логином закрыт на 15 минут.
func (s *UserService) Login(login, password, userAgent, ip string) (*models.Account, *models.Profile, *models.Session, error) {
	login = normalizeLogin(login)

	// слишком много неудачных попыток — пароль даже не проверяем
	s.failedLoginsMu.Lock()
	failed := s.failedLogins[login]
	blocked := failed != nil && failed.count >= 5 && time.Since(failed.since) < 15*time.Minute
	s.failedLoginsMu.Unlock()
	if blocked {
		return nil, nil, nil, ErrTooManyAttempts
	}

	// получаем аккаунт по логину; нет такого — неудачная попытка
	account, err := s.accountRepo.GetByLogin(login)
	if errors.Is(err, sql.ErrNoRows) {
		s.countFailedLogin(login)
		return nil, nil, nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, nil, nil, err
	}

	// проверяем пароль; не подошёл — неудачная попытка
	if !passwordMatches(account.PasswordHash, password) {
		s.countFailedLogin(login)
		return nil, nil, nil, ErrInvalidCredentials
	}

	// вошёл — счётчик неудачных попыток сбрасываем
	s.failedLoginsMu.Lock()
	delete(s.failedLogins, login)
	s.failedLoginsMu.Unlock()

	// получаем профиль аккаунта
	profile, err := s.profileRepo.GetByAccountID(account.ID)
	if err != nil {
		return nil, nil, nil, err
	}

	// открываем сессию
	sess, err := s.newSession(account.ID, profile.ID, userAgent, ip)
	if err != nil {
		return nil, nil, nil, err
	}

	return account, profile, sess, nil
}

// Засчитывает неудачную попытку входа под логином.
// Прошло 15 минут с первой попытки — счёт начинается заново.
func (s *UserService) countFailedLogin(login string) {
	s.failedLoginsMu.Lock()
	defer s.failedLoginsMu.Unlock()

	failed := s.failedLogins[login]
	if failed == nil || time.Since(failed.since) >= 15*time.Minute {
		failed = &failedLogin{since: time.Now()}
		s.failedLogins[login] = failed
	}
	failed.count++
}

// Закрывает сессию с этим токеном.
func (s *UserService) Logout(token string) error {
	// удаляем сессию из бд
	return s.sessionRepo.DeleteByToken(token)
}

// Возвращает действующую сессию по токену.
func (s *UserService) Authenticate(token string) (*models.Session, error) {
	// получаем сессию по токену
	sess, err := s.sessionRepo.GetByToken(token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}

	// проверяем, что сессия не истекла
	if time.Now().After(sess.ExpiresAt) {
		return nil, ErrUnauthorized
	}

	return sess, nil
}

// Возвращает сессии аккаунта — список устройств. Сессия currentID помечается как текущая.
// Истёкшие удаляет фоновая чистка (internal/cleanup).
func (s *UserService) ListSessions(accountID, currentID int64) ([]*models.Session, error) {
	// получаем все сессии аккаунта
	list, err := s.sessionRepo.ListByAccount(accountID)
	if err != nil {
		return nil, err
	}

	// помечаем текущую
	for _, sess := range list {
		sess.Current = sess.ID == currentID
	}

	return list, nil
}

// Завершает сессию аккаунта на другом устройстве.
func (s *UserService) EndSession(accountID, id int64) error {
	// получаем сессию по id
	sess, err := s.sessionRepo.GetByID(id)
	if err != nil {
		return err
	}

	// чужая сессия — как будто её нет
	if sess.AccountID != accountID {
		return sql.ErrNoRows
	}

	// удаляем сессию из бд
	return s.sessionRepo.Delete(id)
}

// Создаёт сессию аккаунта на 30 дней со случайным токеном.
// id профиля запоминаем в сессии, чтобы не искать его на каждом запросе.
func (s *UserService) newSession(accountID, profileID int64, userAgent, ip string) (*models.Session, error) {
	// генерируем токен
	token, err := random.Token(32)
	if err != nil {
		return nil, err
	}

	// сохраняем сессию в бд
	sess := &models.Session{
		Token:     token,
		AccountID: accountID,
		ProfileID: profileID,
		UserAgent: userAgent,
		IP:        ip,
		ExpiresAt: time.Now().AddDate(0, 0, 30),
	}
	err = s.sessionRepo.Create(sess)
	if err != nil {
		return nil, err
	}

	return sess, nil
}
