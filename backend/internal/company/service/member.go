package service

import (
	"database/sql"
	"errors"

	"backend/internal/company/models"
	"backend/internal/company/repository"
)

func (s *CompanyService) GetMember(profileID, companyID int64) (*models.Member, error) {

	member, err := s.memberRepo.GetByProfile(companyID, profileID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotMember
	}
	if err != nil {
		return nil, err
	}

	return member, nil
}

func (s *CompanyService) ListMembers(profileID, companyID int64) ([]*models.Member, error) {

	_, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	return s.memberRepo.ListByCompany(companyID)
}

func (s *CompanyService) JoinByCompanyCode(profileID int64, code string) (*models.Company, error) {

	company, err := s.companyRepo.GetByJoinCode(code)
	if err != nil {
		return nil, err
	}

	_, err = s.memberRepo.GetByProfile(company.ID, profileID)
	if err == nil {
		return nil, ErrAlreadyMember
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	member := &models.Member{
		CompanyID: company.ID,
		ProfileID: profileID,
		Role:      "member",
	}
	err = s.memberRepo.Create(member)
	if err != nil {
		return nil, err
	}

	return company, nil
}

func (s *CompanyService) AddMemberByUserCode(profileID, companyID int64, secretCode string) (*models.Member, error) {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if !me.IsAdmin() {
		return nil, ErrForbidden
	}

	newProfileID, err := s.userService.GetProfileIDBySecretCode(secretCode)
	if err != nil {
		return nil, err
	}

	_, err = s.memberRepo.GetByProfile(companyID, newProfileID)
	if err == nil {
		return nil, ErrAlreadyMember
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	member := &models.Member{
		CompanyID: companyID,
		ProfileID: newProfileID,
		Role:      "member",
	}
	err = s.memberRepo.Create(member)
	if err != nil {
		return nil, err
	}

	return member, nil
}

func (s *CompanyService) RemoveMember(profileID, companyID, targetProfileID int64) error {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	if !me.IsAdmin() {
		return ErrForbidden
	}

	member, err := s.memberRepo.GetByProfile(companyID, targetProfileID)
	if err != nil {
		return err
	}

	if member.Role == "owner" {
		return ErrOwner
	}

	return s.memberRepo.Delete(member.ID)
}

func (s *CompanyService) ChangeRole(profileID, companyID, targetProfileID int64, role string) (*models.Member, error) {

	if role != "admin" && role != "member" {
		return nil, ErrBadRole
	}

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	member, err := s.memberRepo.GetByProfile(companyID, targetProfileID)
	if err != nil {
		return nil, err
	}

	if member.Role == "owner" {
		return nil, ErrOwner
	}

	member.Role = role
	err = s.memberRepo.Update(member)
	if err != nil {
		return nil, err
	}

	return member, nil
}

func (s *CompanyService) TransferOwnership(profileID, companyID, targetProfileID int64) (*models.Member, error) {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	if targetProfileID == profileID {
		return nil, ErrSelfTransfer
	}

	member, err := s.memberRepo.TransferOwnership(me, targetProfileID)
	if errors.Is(err, repository.ErrOwnerChanged) {
		return nil, ErrForbidden
	}
	return member, err
}

func (s *CompanyService) Leave(profileID, companyID int64) error {

	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	if me.Role == "owner" {
		return ErrOwner
	}

	return s.memberRepo.Delete(me.ID)
}
