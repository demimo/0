package service

import (
	"database/sql"
	"io"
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

func (s *UserService) SetAvatar(accountID int64, upload filemodels.Upload) (*models.Profile, error) {

	if !strings.HasPrefix(upload.Type, "image/") {
		return nil, ErrNotImage
	}

	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	file, err := s.fileService.Save(profile.ID, upload)
	if err != nil {
		return nil, err
	}

	profile.AvatarFileID = &file.ID
	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *UserService) DeleteAvatar(accountID int64) (*models.Profile, error) {

	profile, err := s.profileRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	profile.AvatarFileID = nil
	err = s.profileRepo.Update(profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *UserService) GetAvatar(profileID int64) (string, io.ReadCloser, error) {

	profile, err := s.profileRepo.GetByID(profileID)
	if err != nil {
		return "", nil, err
	}

	if profile.AvatarFileID == nil {
		return "", nil, sql.ErrNoRows
	}

	file, reader, err := s.fileService.Open(*profile.AvatarFileID)
	if err != nil {
		return "", nil, err
	}

	return file.Type, reader, nil
}
