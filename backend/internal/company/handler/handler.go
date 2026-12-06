package handler

import (
	"backend/internal/company/service"
)

// CompanyHandler — все HTTP-обработчики модуля company.
// Компании — в company.go, участники — в member.go.
type CompanyHandler struct {
	companyService *service.CompanyService
}

func NewCompanyHandler(companyService *service.CompanyService) *CompanyHandler {
	return &CompanyHandler{companyService: companyService}
}
