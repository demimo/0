package handler

import (
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *CompanyHandler) JoinByCompanyCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.JoinByCompanyCode(profileID, strings.TrimSpace(req.Code))
	platform.Respond(w, 200, company, err)
}

func (h *CompanyHandler) AddMemberByUserCode(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	var req struct {
		SecretCode string `json:"secret_code"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}

	member, err := h.companyService.AddMemberByUserCode(profileID, companyID, strings.TrimSpace(req.SecretCode))
	platform.Respond(w, 201, member, err)
}

func (h *CompanyHandler) RemoveMember(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	platform.Respond(w, http.StatusNoContent, nil, h.companyService.RemoveMember(profileID, companyID, targetProfileID))
}

func (h *CompanyHandler) ChangeRole(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return
	}

	member, err := h.companyService.ChangeRole(profileID, companyID, targetProfileID, req.Role)
	platform.Respond(w, 200, member, err)
}

func (h *CompanyHandler) TransferOwnership(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	member, err := h.companyService.TransferOwnership(profileID, companyID, targetProfileID)
	platform.Respond(w, 200, member, err)
}
