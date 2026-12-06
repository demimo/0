package service

import (
	"backend/internal/company/models"
	"backend/internal/platform/random"
)

// Создаёт компанию; создатель становится её владельцем.
func (s *CompanyService) Create(profileID int64, name string) (*models.Company, error) {
	// генерируем код вступления
	code, err := random.Token(8)
	if err != nil {
		return nil, err
	}

	// сохраняем компанию в бд
	company := &models.Company{
		Name:     name,
		JoinCode: code,
	}
	err = s.companyRepo.Create(company)
	if err != nil {
		return nil, err
	}

	// добавляем создателя владельцем
	owner := &models.Member{
		CompanyID: company.ID,
		ProfileID: profileID,
		Role:      "owner",
	}
	err = s.memberRepo.Create(owner)
	if err != nil {
		// владелец не добавился — удаляем компанию, чтобы не осталась без участников
		s.companyRepo.Delete(company.ID)
		return nil, err
	}

	return company, nil
}

// Возвращает компанию; видна только её участникам.
func (s *CompanyService) Get(profileID, companyID int64) (*models.Company, error) {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// получаем компанию по id
	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	// код компании видят только владелец и админ
	if !me.IsAdmin() {
		company.JoinCode = ""
	}

	return company, nil
}

// Возвращает компании, в которых состоит профиль; код компании — только там,
// где он владелец или админ.
func (s *CompanyService) ListMyCompanies(profileID int64) ([]*models.Company, error) {
	return s.companyRepo.ListByMember(profileID)
}

// Меняет название компании. Только владелец.
func (s *CompanyService) Rename(profileID, companyID int64, name string) (*models.Company, error) {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// переименовать может только владелец
	if me.Role != "owner" {
		return nil, ErrForbidden
	}

	// получаем компанию по id
	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	// сохраняем новое название в бд
	company.Name = name
	err = s.companyRepo.Update(company)
	if err != nil {
		return nil, err
	}

	return company, nil
}

// Выдаёт компании новый код вступления; старый перестаёт работать.
// Только владелец и админ — как и добавление участников.
func (s *CompanyService) RegenerateJoinCode(profileID, companyID int64) (*models.Company, error) {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// менять код может только владелец или админ
	if !me.IsAdmin() {
		return nil, ErrForbidden
	}

	// получаем компанию по id
	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, err
	}

	// генерируем новый код
	code, err := random.Token(8)
	if err != nil {
		return nil, err
	}

	// сохраняем код в бд
	company.JoinCode = code
	err = s.companyRepo.Update(company)
	if err != nil {
		return nil, err
	}

	return company, nil
}

// Удаляет компанию вместе с участниками. Только владелец.
// Её задачи и сообщения удалит фоновая чистка (internal/cleanup).
func (s *CompanyService) Delete(profileID, companyID int64) error {
	// получаем себя как участника компании
	me, err := s.GetMember(profileID, companyID)
	if err != nil {
		return err
	}

	// удалить может только владелец
	if me.Role != "owner" {
		return ErrForbidden
	}

	// удаляем компанию из бд; участников база удалит сама
	return s.companyRepo.Delete(companyID)
}
