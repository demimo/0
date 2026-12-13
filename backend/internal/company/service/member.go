package service

import (
	"database/sql"
	"errors"

	"backend/internal/company/models"
)

// Возвращает участника компании по id его профиля; роль — в member.Role.
// Не участник — ErrNotMember. Нужен модулям задач и сообщений, чтобы проверять права.
func (s *CompanyService) GetMember(profileID, companyID int64) (*models.Member, error) {
	// находим вступление профиля в компанию
	member, err := s.memberRepo.GetByProfile(companyID, profileID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotMember
	}
	if err != nil {
		return nil, err
	}

	return member, nil
}

// Возвращает участников компании; список виден только участникам.
func (s *CompanyService) ListMembers(profileID, companyID int64) ([]*models.Member, error) {
	// проверяем, что профиль — участник компании
	_, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// получаем участников компании
	return s.memberRepo.ListByCompany(companyID)
}

// Пользователь сам вступает в компанию по её коду, обычным участником.
func (s *CompanyService) JoinByCompanyCode(profileID int64, code string) (*models.Company, error) {
	// ищем компанию по коду
	company, err := s.companyRepo.GetByJoinCode(code)
	if err != nil {
		return nil, err
	}

	// уже участник — второй раз не добавляем
	_, err = s.memberRepo.GetByProfile(company.ID, profileID)
	if err == nil {
		return nil, ErrAlreadyMember
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// сохраняем участника в бд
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

// Владелец или админ добавляет пользователя обычным участником по его секретному коду:
// код пользователь передал им сам. profileID — тот, кто добавляет.
func (s *CompanyService) AddMemberByUserCode(profileID, companyID int64, secretCode string) (*models.Member, error) {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// добавлять может только владелец или админ
	if !me.IsAdmin() {
		return nil, ErrForbidden
	}

	// находим профиль пользователя по его секретному коду
	newProfileID, err := s.userService.GetProfileIDBySecretCode(secretCode)
	if err != nil {
		return nil, err
	}

	// уже участник — второй раз не добавляем
	_, err = s.memberRepo.GetByProfile(companyID, newProfileID)
	if err == nil {
		return nil, ErrAlreadyMember
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// сохраняем участника в бд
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

// Удаляет участника targetProfileID из компании. Только владелец и админ.
// Владельца удалить нельзя.
func (s *CompanyService) RemoveMember(profileID, companyID, targetProfileID int64) error {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	// удалять может только владелец или админ
	if !me.IsAdmin() {
		return ErrForbidden
	}

	// находим участника в этой компании
	member, err := s.memberRepo.GetByProfile(companyID, targetProfileID)
	if err != nil {
		return err
	}

	// владельца удалить нельзя
	if member.Role == "owner" {
		return ErrOwner
	}

	// удаляем участника из бд
	return s.memberRepo.Delete(member.ID)
}

// Меняет роль участника targetProfileID на admin или member. Только владелец.
// Сделать владельцем — отдельный метод TransferOwnership.
func (s *CompanyService) ChangeRole(profileID, companyID, targetProfileID int64, role string) (*models.Member, error) {
	// роль может быть только admin или member
	if role != "admin" && role != "member" {
		return nil, ErrBadRole
	}

	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// менять роли может только владелец
	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	// находим участника в этой компании
	member, err := s.memberRepo.GetByProfile(companyID, targetProfileID)
	if err != nil {
		return nil, err
	}

	// роль владельца не меняется — он может только передать владение
	if member.Role == "owner" {
		return nil, ErrOwner
	}

	// сохраняем новую роль в бд
	member.Role = role
	err = s.memberRepo.Update(member)
	if err != nil {
		return nil, err
	}

	return member, nil
}

// Передаёт владение компанией участнику targetProfileID. Только владелец.
// Участник становится владельцем, прежний владелец — админом. Владелец в компании всегда один.
func (s *CompanyService) TransferOwnership(profileID, companyID, targetProfileID int64) (*models.Member, error) {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// передать владение может только владелец
	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	// находим участника в этой компании
	member, err := s.memberRepo.GetByProfile(companyID, targetProfileID)
	if err != nil {
		return nil, err
	}

	// самому себе передать нельзя
	if member.ID == me.ID {
		return nil, ErrSelfTransfer
	}

	// участник становится владельцем
	member.Role = "owner"
	err = s.memberRepo.Update(member)
	if err != nil {
		return nil, err
	}

	// прежний владелец становится админом
	me.Role = "admin"
	err = s.memberRepo.Update(me)
	if err != nil {
		return nil, err
	}

	return member, nil
}

// Убирает профиль из компании.
// Владелец выйти не может — сначала передаёт владение через TransferOwnership.
func (s *CompanyService) Leave(profileID, companyID int64) error {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	// владелец выйти не может
	if me.Role == "owner" {
		return ErrOwner
	}

	// удаляем участника из бд
	return s.memberRepo.Delete(me.ID)
}
