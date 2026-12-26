package service

import (
	"database/sql"
	"errors"
	"time"

	"backend/internal/platform/random"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

func (s *UserService) Register(login, password, displayName, userAgent, ip string) (*models.Account, *models.Profile, *models.Session, error) {

	hash, err := hashPassword(password)
	if err != nil {
		return nil, nil, nil, err
	}

	code, err := random.Token(8)
	if err != nil {
		return nil, nil, nil, err
	}

	sess, err := newSession(userAgent, ip)
	if err != nil {
		return nil, nil, nil, err
	}
	account := &models.Account{
		Login:        normalizeLogin(login),
		PasswordHash: hash,
		SecretCode:   code,
	}
	profile := &models.Profile{DisplayName: displayName}
	err = s.accountRepo.Register(account, profile, sess)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil, nil, nil, ErrLoginTaken
	}
	if err != nil {
		return nil, nil, nil, err
	}

	return account, profile, sess, nil
}

func (s *UserService) Login(login, password, userAgent, ip string) (*models.Account, *models.Profile, *models.Session, error) {
	login = normalizeLogin(login)

	s.failedLoginsMu.Lock()
	failed := s.failedLogins[login]
	blocked := failed != nil && failed.count >= 5 && time.Since(failed.since) < 15*time.Minute
	s.failedLoginsMu.Unlock()
	if blocked {
		return nil, nil, nil, ErrTooManyAttempts
	}

	account, err := s.accountRepo.GetByLogin(login)
	if errors.Is(err, sql.ErrNoRows) {
		s.countFailedLogin(login)
		return nil, nil, nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, nil, nil, err
	}

	if !passwordMatches(account.PasswordHash, password) {
		s.countFailedLogin(login)
		return nil, nil, nil, ErrInvalidCredentials
	}

	s.failedLoginsMu.Lock()
	delete(s.failedLogins, login)
	s.failedLoginsMu.Unlock()

	profile, err := s.profileRepo.GetByAccountID(account.ID)
	if err != nil {
		return nil, nil, nil, err
	}

	sess, err := newSession(userAgent, ip)
	if err != nil {
		return nil, nil, nil, err
	}
	sess.AccountID, sess.ProfileID = account.ID, profile.ID
	if err := s.sessionRepo.Create(sess); err != nil {
		return nil, nil, nil, err
	}

	return account, profile, sess, nil
}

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

func (s *UserService) Logout(token string) error {

	return s.sessionRepo.DeleteByToken(token)
}

func (s *UserService) Authenticate(token string) (*models.Session, error) {

	sess, err := s.sessionRepo.GetByToken(token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}

	if time.Now().After(sess.ExpiresAt) {
		return nil, ErrUnauthorized
	}

	return sess, nil
}

func (s *UserService) ListSessions(accountID, currentID int64) ([]*models.Session, error) {

	list, err := s.sessionRepo.ListByAccount(accountID)
	if err != nil {
		return nil, err
	}

	for _, sess := range list {
		sess.Current = sess.ID == currentID
	}

	return list, nil
}

func (s *UserService) EndSession(accountID, id int64) error {

	sess, err := s.sessionRepo.GetByID(id)
	if err != nil {
		return err
	}

	if sess.AccountID != accountID {
		return sql.ErrNoRows
	}

	return s.sessionRepo.Delete(id)
}

func newSession(userAgent, ip string) (*models.Session, error) {

	token, err := random.Token(32)
	if err != nil {
		return nil, err
	}

	return &models.Session{
		Token:     token,
		UserAgent: userAgent,
		IP:        ip,
		ExpiresAt: time.Now().AddDate(0, 0, 30),
	}, nil
}
