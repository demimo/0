package service

import (
	"database/sql"
	"errors"
	"time"

	"backend/internal/platform/random"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

func (s *UserService) GetAccount(id int64) (*models.Account, error) {

	return s.accountRepo.GetByID(id)
}

func (s *UserService) ChangeLogin(id int64, login string) (*models.Account, error) {

	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	account.Login = normalizeLogin(login)
	err = s.accountRepo.Update(account)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil, ErrLoginTaken
	}
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *UserService) ChangePassword(id, currentSessionID int64, oldPassword, newPassword string) error {

	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return err
	}

	if !passwordMatches(account.PasswordHash, oldPassword) {
		return ErrWrongPassword
	}

	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	account.PasswordHash = hash
	err = s.accountRepo.Update(account)
	if err != nil {
		return err
	}

	sessions, err := s.sessionRepo.ListByAccount(id)
	if err != nil {
		return err
	}

	for _, sess := range sessions {

		if sess.ID == currentSessionID {
			continue
		}

		err = s.sessionRepo.Delete(sess.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *UserService) RegenerateSecretCode(id int64) (string, error) {

	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return "", err
	}

	code, err := random.Token(8)
	if err != nil {
		return "", err
	}

	account.SecretCode = code
	err = s.accountRepo.Update(account)
	if err != nil {
		return "", err
	}

	return code, nil
}

type ProfileData interface {
	DeleteProfileData(tx *sql.Tx, profileID int64) error
}

func (s *UserService) OnProfileDelete(modules ...ProfileData) {
	s.profileData = modules
}

func (s *UserService) DeleteAccount(id int64) error {
	return s.accountRepo.Delete(id, func(tx *sql.Tx, profileID int64, avatarID *int64) error {
		for _, module := range s.profileData {
			if err := module.DeleteProfileData(tx, profileID); err != nil {
				return err
			}
		}
		return s.releaseAvatar(tx, avatarID)
	})
}

func (s *UserService) Cleanup(_ time.Time) error {
	return s.sessionRepo.DeleteExpired()
}
