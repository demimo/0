package service

import (
	"database/sql"
	"time"
)

func (s *ChatService) DeleteProfileData(tx *sql.Tx, profileID int64) error {
	files, err := s.repo.DeleteByProfile(tx, profileID)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeleteCompanyData(tx *sql.Tx, companyIDs []int64) error {
	files, err := s.repo.DeleteByCompany(tx, companyIDs)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeleteCompanyTaskMessages(tx *sql.Tx, ids []int64) error {
	files, err := s.repo.DeleteByTask(tx, ids)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeletePersonalTaskMessages(tx *sql.Tx, ids []int64) error {
	files, err := s.repo.DeletePersonal(tx, ids)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) Cleanup(_ time.Time) error {
	return s.repo.DeleteOrphans()
}
