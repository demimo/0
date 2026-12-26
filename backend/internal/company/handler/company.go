package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/internal/platform"
)

func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Name string `json:"name"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		platform.BadRequest(w, "нужно name")
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.Create(profileID, name)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 201, company)
}

func (h *CompanyHandler) Get(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.Get(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, company)
}

func (h *CompanyHandler) ListMyCompanies(w http.ResponseWriter, r *http.Request) {

	profileID := platform.CurrentProfileID(r)

	list, err := h.companyService.ListMyCompanies(profileID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *CompanyHandler) Rename(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		platform.BadRequest(w, "нужно name")
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.Rename(profileID, companyID, name)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, company)
}

func (h *CompanyHandler) RegenerateJoinCode(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	company, err := h.companyService.RegenerateJoinCode(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, company)
}

func (h *CompanyHandler) Delete(w http.ResponseWriter, r *http.Request) {

	companyID, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profileID := platform.CurrentProfileID(r)

	err = h.companyService.Delete(profileID, companyID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	w.WriteHeader(204)
}
