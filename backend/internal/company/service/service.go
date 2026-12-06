package service

import (
	"backend/internal/company/repository"
	userservice "backend/internal/user/service"
)

// CompanyService — вся логика модуля company.
// Компании — в company.go, участники — в member.go.
//
// Права:
//   - владелец (owner): переименовать, удалить компанию, менять роли, передать владение;
//   - владелец и админ (admin): добавлять и удалять участников, менять код компании;
//   - любой участник: смотреть компанию и участников, выйти.
type CompanyService struct {
	companyRepo *repository.CompanyRepo
	memberRepo  *repository.MemberRepo
	userService *userservice.UserService
}

func NewCompanyService(
	companyRepo *repository.CompanyRepo,
	memberRepo *repository.MemberRepo,
	userService *userservice.UserService,
) *CompanyService {
	return &CompanyService{
		companyRepo: companyRepo,
		memberRepo:  memberRepo,
		userService: userService,
	}
}
