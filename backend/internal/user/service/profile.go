package service

import (
	"database/sql"
	"io"
	"strings"

	"backend/internal/platform/files"
	"backend/internal/user/models"
)

// Возвращает, сколько байт занимают файлы профиля аккаунта accountID и сколько ему можно.
func (s *UserService) GetStorage(accountID int64) (used, quota int64, err error) {
	// получаем профиль аккаунта — файлы записаны на него
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return 0, 0, err
	}

	// считаем занятое место
	return s.files.Usage(profile.ID)
}

// Возвращает любой профиль по id: профили публичные.
func (s *UserService) GetProfile(id int64) (*models.Profile, error) {
	// получаем профиль по id
	return s.profileRepo.GetByID(id)
}

// Возвращает профили с этими id одним запросом: имена и аватары участников,
// авторов сообщений. Удалённых в ответе просто нет.
func (s *UserService) ListProfiles(ids []int64) ([]*models.Profile, error) {
	return s.profileRepo.ListByIDs(ids)
}

// Возвращает профиль аккаунта accountID.
func (s *UserService) GetMyProfile(accountID int64) (*models.Profile, error) {
	// получаем профиль аккаунта
	return s.profileRepo.GetByAccountID(accountID)
}

// Находит профиль по секретному коду аккаунта.
// Нужен модулю компаний, чтобы добавить пользователя по его коду.
func (s *UserService) GetProfileIDBySecretCode(code string) (int64, error) {
	// ищем аккаунт по секретному коду
	account, err := s.accountRepo.GetBySecretCode(code)
	if err != nil {
		return 0, err
	}

	// получаем профиль аккаунта
	profile, err := s.profileRepo.GetByAccountID(account.ID)
	if err != nil {
		return 0, err
	}

	return profile.ID, nil
}

// Находит профиль по секретному коду аккаунта — так пользователи находят друг друга.
func (s *UserService) GetProfileBySecretCode(code string) (*models.Profile, error) {
	// находим id профиля по коду
	profileID, err := s.GetProfileIDBySecretCode(code)
	if err != nil {
		return nil, err
	}

	// получаем профиль по id
	return s.profileRepo.GetByID(profileID)
}

// Меняет профиль аккаунта accountID.
// nil в поле — «не трогать».
func (s *UserService) UpdateProfile(accountID int64, displayName, bio *string) (*models.Profile, error) {
	// получаем профиль аккаунта
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	// меняем только переданные поля
	if displayName != nil {
		profile.DisplayName = *displayName
	}
	if bio != nil {
		profile.Bio = *bio
	}

	// сохраняем профиль в бд
	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// Ставит аватар профилю аккаунта accountID. Принимается только картинка.
// Прежнюю картинку удалит фоновая чистка (internal/cleanup).
func (s *UserService) SetAvatar(accountID int64, upload files.Upload) (*models.Profile, error) {
	// аватар может быть только картинкой
	if !strings.HasPrefix(upload.Type, "image/") {
		return nil, ErrNotImage
	}

	// получаем профиль аккаунта
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	// сохраняем картинку в хранилище файлов
	file, err := s.files.Save(profile.ID, upload)
	if err != nil {
		return nil, err
	}

	// сохраняем аватар в бд
	profile.AvatarFileID = &file.ID
	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// Убирает аватар у профиля аккаунта accountID.
func (s *UserService) DeleteAvatar(accountID int64) (*models.Profile, error) {
	// получаем профиль аккаунта
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	// сохраняем профиль без аватара в бд
	profile.AvatarFileID = nil
	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// Открывает картинку аватара любого профиля: профили публичные.
// Закрыть после чтения обязательно. Аватара нет — sql.ErrNoRows.
func (s *UserService) GetAvatar(profileID int64) (string, io.ReadCloser, error) {
	// получаем профиль по id
	profile, err := s.profileRepo.GetByID(profileID)
	if err != nil {
		return "", nil, err
	}

	// аватара нет — как будто его нет
	if profile.AvatarFileID == nil {
		return "", nil, sql.ErrNoRows
	}

	// открываем картинку
	file, reader, err := s.files.Get(*profile.AvatarFileID)
	if err != nil {
		return "", nil, err
	}

	return file.Type, reader, nil
}
