package service

import (
	"backend/internal/company/models"
	"backend/internal/platform/random"
)

func (s *CompanyService) Create(profileID int64, name string) (*models.Company, error) {

	code, err := random.Token(8)
	if err != nil {
		return nil, err
	}

	company := &models.Company{
		Name:     name,
		JoinCode: code,
	}
	err = s.companyRepo.CreateWithOwner(company, profileID)
	if err != nil {
		return nil, err
	}

	return company, nil
}

func (s *CompanyService) Get(profileID, companyID int64) (*models.Company, error) {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	if !me.IsAdmin() {
		company.JoinCode = ""
	}

	return company, nil
}

func (s *CompanyService) ListMyCompanies(profileID int64) ([]*models.Company, error) {
	return s.companyRepo.ListByMember(profileID)
}

func (s *CompanyService) Rename(profileID, companyID int64, name string) (*models.Company, error) {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	company.Name = name
	err = s.companyRepo.Update(company)
	if err != nil {
		return nil, err
	}

	return company, nil
}

func (s *CompanyService) RegenerateJoinCode(profileID, companyID int64) (*models.Company, error) {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if !me.IsAdmin() {
		return nil, ErrForbidden
	}

	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	code, err := random.Token(8)
	if err != nil {
		return nil, err
	}

	company.JoinCode = code
	err = s.companyRepo.Update(company)
	if err != nil {
		return nil, err
	}

	return company, nil
}

func (s *CompanyService) Delete(profileID, companyID int64) error {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	if me.Role != "owner" {
		return ErrForbidden
	}

	return s.companyRepo.Delete(companyID, s.deleteData)
}
