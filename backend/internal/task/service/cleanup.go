package service

import (
	"database/sql"
	"errors"
	"time"
)

type TaskMessages interface {
	DeleteCompanyTaskMessages(tx *sql.Tx, ids []int64) error
	DeletePersonalTaskMessages(tx *sql.Tx, ids []int64) error
}

func (s *TaskService) OnTaskDelete(messages TaskMessages) {
	s.messages = messages
}

func (s *TaskService) DeleteCompanyData(tx *sql.Tx, companyIDs []int64) error {
	ids, err := s.companyTaskRepo.DeleteByCompany(tx, companyIDs)
	if err != nil || len(ids) == 0 {
		return err
	}
	return s.messages.DeleteCompanyTaskMessages(tx, ids)
}

func (s *TaskService) DeleteProfileData(tx *sql.Tx, profileID int64) error {
	ids, err := s.personalTaskRepo.DeleteByAuthor(tx, profileID)
	if err != nil || len(ids) == 0 {
		return err
	}
	return s.messages.DeletePersonalTaskMessages(tx, ids)
}

func (s *TaskService) Cleanup(_ time.Time) error {
	return errors.Join(
		s.companyTaskRepo.DeleteOrphans(s.messages.DeleteCompanyTaskMessages),
		s.personalTaskRepo.DeleteOrphans(s.messages.DeletePersonalTaskMessages),
	)
}
