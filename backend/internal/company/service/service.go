package service

import (
	"backend/internal/company/repository"
	userservice "backend/internal/user/service"
)

type CompanyService struct {
	companyRepo *repository.CompanyRepo
	companyData []CompanyData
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
