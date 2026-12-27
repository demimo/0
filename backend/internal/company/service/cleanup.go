package service

import (
	"database/sql"
	"time"
)

type CompanyData interface {
	DeleteCompanyData(tx *sql.Tx, companyIDs []int64) error
}

func (s *CompanyService) OnCompanyDelete(modules ...CompanyData) {
	s.companyData = modules
}

func (s *CompanyService) deleteData(tx *sql.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	for _, module := range s.companyData {
		if err := module.DeleteCompanyData(tx, ids); err != nil {
			return err
		}
	}
	return nil
}

func (s *CompanyService) DeleteProfileData(tx *sql.Tx, profileID int64) error {
	ids, err := s.memberRepo.DeleteByProfile(tx, profileID)
	if err != nil || len(ids) == 0 {
		return err
	}
	if err := s.companyRepo.DeleteByIDs(tx, ids); err != nil {
		return err
	}
	return s.deleteData(tx, ids)
}

func (s *CompanyService) Cleanup(before time.Time) error {
	return s.companyRepo.DeleteOrphans(before, s.deleteData)
}
