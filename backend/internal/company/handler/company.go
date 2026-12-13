package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

// POST /companies: создаёт компанию, создатель становится владельцем.
func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса
	var req struct {
		Name string `json:"name"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// проверяем, что название передано
	name := strings.TrimSpace(req.Name)
	if name == "" {
		platform.BadRequest(w, "нужно name")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	company, err := h.companyService.Create(profileID, name)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём созданную компанию
	platform.WriteJSON(w, 201, company)
}

// GET /companies/{id}: компания, видна только участникам.
func (h *CompanyHandler) Get(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	company, err := h.companyService.Get(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём компанию
	platform.WriteJSON(w, 200, company)
}

// GET /companies: компании, в которых состоит пользователь.
func (h *CompanyHandler) ListMyCompanies(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	list, err := h.companyService.ListMyCompanies(profileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём список компаний
	platform.WriteJSON(w, 200, list)
}

// PUT /companies/{id}: новое название, только владелец.
func (h *CompanyHandler) Rename(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// читаем тело запроса
	var req struct {
		Name string `json:"name"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// проверяем, что название передано
	name := strings.TrimSpace(req.Name)
	if name == "" {
		platform.BadRequest(w, "нужно name")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	company, err := h.companyService.Rename(profileID, companyID, name)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённую компанию
	platform.WriteJSON(w, 200, company)
}

// POST /companies/{id}/join-code: новый код компании, владелец и админ.
func (h *CompanyHandler) RegenerateJoinCode(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	company, err := h.companyService.RegenerateJoinCode(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём компанию с новым кодом
	platform.WriteJSON(w, 200, company)
}

// DELETE /companies/{id}: удалить компанию, только владелец.
func (h *CompanyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// получаем id компании из пути
	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// узнаём, кто отправил запрос
	profileID := platform.CurrentProfileID(r)

	// вызываем сервис
	err = h.companyService.Delete(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
