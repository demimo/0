package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

// GET /companies/{id}/members: участники, видны только участникам.
func (h *CompanyHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	list, err := h.companyService.ListMembers(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём список участников
	platform.WriteJSON(w, 200, list)
}

// POST /companies/join: вступить в компанию по её коду.
func (h *CompanyHandler) JoinByCompanyCode(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		Code string `json:"code"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	company, err := h.companyService.JoinByCompanyCode(profileID, strings.TrimSpace(req.Code))
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём компанию, в которую вступили
	platform.WriteJSON(w, 200, company)
}

// POST /companies/{id}/members: добавить пользователя по его секретному коду.
// Только владелец и админ.
func (h *CompanyHandler) AddMemberByUserCode(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем тело запроса
	var req struct {
		SecretCode string `json:"secret_code"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	member, err := h.companyService.AddMemberByUserCode(profileID, companyID, strings.TrimSpace(req.SecretCode))
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём нового участника
	platform.WriteJSON(w, 201, member)
}

// DELETE /companies/{id}/members/{profileId}: удалить участника.
// Только владелец и админ.
func (h *CompanyHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// получаем из пути id профиля участника, с которым действуем
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	err = h.companyService.RemoveMember(profileID, companyID, targetProfileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}

// PUT /companies/{id}/members/{profileId}: сменить роль на admin или member, только владелец.
func (h *CompanyHandler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// получаем из пути id профиля участника, с которым действуем
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	// читаем тело запроса
	var req struct {
		Role string `json:"role"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	member, err := h.companyService.ChangeRole(profileID, companyID, targetProfileID, req.Role)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём участника с новой ролью
	platform.WriteJSON(w, 200, member)
}

// POST /companies/{id}/members/{profileId}/transfer-ownership:
// сделать участника владельцем, только владелец. Сам владелец становится админом.
func (h *CompanyHandler) TransferOwnership(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// получаем из пути id профиля участника, с которым действуем
	targetProfileID, err := platform.PathID(r, "profileId")
	if err != nil {
		platform.BadRequest(w, "неверный id профиля")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	member, err := h.companyService.TransferOwnership(profileID, companyID, targetProfileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём нового владельца
	platform.WriteJSON(w, 200, member)
}

// POST /companies/{id}/leave: выйти из компании.
func (h *CompanyHandler) Leave(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	err = h.companyService.Leave(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
