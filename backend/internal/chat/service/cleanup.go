package service

import (
	"database/sql"
	"errors"
	"time"
)

func (s *ChatService) DeleteProfileData(tx *sql.Tx, profileID int64) error {
	files, err := s.directMessageRepo.DeleteByProfile(tx, profileID)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeleteCompanyData(tx *sql.Tx, companyIDs []int64) error {
	files, err := s.companyMessageRepo.DeleteByCompany(tx, companyIDs)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeleteCompanyTaskMessages(tx *sql.Tx, ids []int64) error {
	files, err := s.companyTaskMessageRepo.DeleteByTask(tx, ids)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) DeletePersonalTaskMessages(tx *sql.Tx, ids []int64) error {
	files, err := s.companyTaskMessageRepo.DeletePersonal(tx, ids)
	if err != nil {
		return err
	}
	return s.fileService.Release(tx, files)
}

func (s *ChatService) Cleanup(_ time.Time) error {
	return errors.Join(
		s.companyMessageRepo.DeleteOrphans(),
		s.companyTaskMessageRepo.DeleteOrphans(),
		s.directMessageRepo.DeleteOrphans(),
	)
}
