package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *CompanyHandler) ListMembers(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	list, err := h.companyService.ListMembers(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *CompanyHandler) JoinByCompanyCode(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Code string `json:"code"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.JoinByCompanyCode(profileID, strings.TrimSpace(req.Code))
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, company)
}

func (h *CompanyHandler) AddMemberByUserCode(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	var req struct {
		SecretCode string `json:"secret_code"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	profileID := platform.CurrentProfileID(r)

	member, err := h.companyService.AddMemberByUserCode(profileID, companyID, strings.TrimSpace(req.SecretCode))
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, member)
}

func (h *CompanyHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	profileID := platform.CurrentProfileID(r)

	err = h.companyService.RemoveMember(profileID, companyID, targetProfileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

func (h *CompanyHandler) ChangeRole(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	profileID := platform.CurrentProfileID(r)

	member, err := h.companyService.ChangeRole(profileID, companyID, targetProfileID, req.Role)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, member)
}

func (h *CompanyHandler) TransferOwnership(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	profileID := platform.CurrentProfileID(r)

	member, err := h.companyService.TransferOwnership(profileID, companyID, targetProfileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, member)
}

func (h *CompanyHandler) Leave(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	err = h.companyService.Leave(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
