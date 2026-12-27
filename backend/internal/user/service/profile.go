package service

import (
	"database/sql"
	"strings"

	filemodels "backend/internal/file/models"
	"backend/internal/user/models"
)

func (s *UserService) GetProfile(id int64) (*models.Profile, error) {

	return s.profileRepo.GetByID(id)
}

func (s *UserService) ListProfiles(ids []int64) ([]*models.Profile, error) {
	return s.profileRepo.ListByIDs(ids)
}

func (s *UserService) GetMyProfile(accountID int64) (*models.Profile, error) {

	return s.profileRepo.GetByAccountID(accountID)
}

func (s *UserService) GetProfileIDBySecretCode(code string) (int64, error) {

	account, err := s.accountRepo.GetBySecretCode(code)
	if err != nil {
		return 0, err
	}

	profile, err := s.profileRepo.GetByAccountID(account.ID)
	if err != nil {
		return 0, err
	}

	return profile.ID, nil
}

func (s *UserService) GetProfileBySecretCode(code string) (*models.Profile, error) {

	profileID, err := s.GetProfileIDBySecretCode(code)
	if err != nil {
		return nil, err
	}

	return s.profileRepo.GetByID(profileID)
}

func (s *UserService) UpdateProfile(accountID int64, displayName, bio *string) (*models.Profile, error) {

	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	if displayName != nil {
		profile.DisplayName = *displayName
	}
	if bio != nil {
		profile.Bio = *bio
	}

	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *UserService) SetAvatar(accountID int64, uploadID string) (*models.Profile, error) {
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}
	err = s.fileService.SaveLinked(profile.ID, uploadID, func(tx *sql.Tx, file *filemodels.File) error {
		if !strings.HasPrefix(file.Type, "image/") {
			return ErrNotImage
		}
		profile.AvatarFileID = &file.ID
		return s.updateAvatar(tx, profile)
	})
	return profile, err
}

func (s *UserService) DeleteAvatar(accountID int64) (*models.Profile, error) {
	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}
	profile.AvatarFileID = nil
	err = s.profileRepo.InTx(func(tx *sql.Tx) error {
		return s.updateAvatar(tx, profile)
	})
	return profile, err
}

func (s *UserService) updateAvatar(tx *sql.Tx, profile *models.Profile) error {
	oldID, err := s.profileRepo.UpdateAvatar(tx, profile)
	if err != nil {
		return err
	}
	return s.releaseAvatar(tx, oldID)
}

func (s *UserService) releaseAvatar(tx *sql.Tx, id *int64) error {
	if id == nil {
		return nil
	}
	return s.fileService.Release(tx, []int64{*id})
}

func (s *UserService) GetAvatar(profileID int64) (string, error) {
	profile, err := s.profileRepo.GetByID(profileID)
	if err != nil {
		return "", err
	}
	if profile.AvatarFileID == nil {
		return "", sql.ErrNoRows
	}
	return s.fileService.DownloadURL(*profile.AvatarFileID)
}
