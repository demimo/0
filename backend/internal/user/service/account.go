package service

import (
	"errors"

	"backend/internal/platform/random"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// Возвращает аккаунт по id.
func (s *UserService) GetAccount(id int64) (*models.Account, error) {
	// получаем аккаунт по id
	return s.accountRepo.GetByID(id)
}

// Меняет логин аккаунта.
func (s *UserService) ChangeLogin(id int64, login string) (*models.Account, error) {
	// получаем аккаунт по id
	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// сохраняем новый логин в бд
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

// Проверяет старый пароль, ставит новый и завершает
// все сессии, кроме текущей: если пароль утёк, чужие входы обрываются.
func (s *UserService) ChangePassword(id, currentSessionID int64, oldPassword, newPassword string) error {
	// получаем аккаунт по id
	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return err
	}

	// проверяем старый пароль
	if !passwordMatches(account.PasswordHash, oldPassword) {
		return ErrWrongPassword
	}

	// хешируем новый пароль
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	// сохраняем хеш в бд
	account.PasswordHash = hash
	err = s.accountRepo.Update(account)
	if err != nil {
		return err
	}

	// получаем все сессии аккаунта
	sessions, err := s.sessionRepo.ListByAccount(id)
	if err != nil {
		return err
	}

	// удаляем все сессии, кроме текущей
	for _, sess := range sessions {
		// текущую оставляем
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

// Выдаёт новый секретный код; старый перестаёт работать.
func (s *UserService) RegenerateSecretCode(id int64) (string, error) {
	// получаем аккаунт по id
	account, err := s.accountRepo.GetByID(id)
	if err != nil {
		return "", err
	}

	// генерируем новый код
	code, err := random.Token(8)
	if err != nil {
		return "", err
	}

	// сохраняем код в бд
	account.SecretCode = code
	err = s.accountRepo.Update(account)
	if err != nil {
		return "", err
	}

	return code, nil
}

// Удаляет аккаунт вместе с профилем и сессиями.
// Участие в компаниях и личные задачи профиля удалит фоновая чистка (internal/cleanup).
func (s *UserService) DeleteAccount(id int64) error {
	// удаляем аккаунт из бд, профиль и сессии удалятся каскадом
	return s.accountRepo.Delete(id)
}
