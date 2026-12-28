package handler

import (
	"net/http"
	"strings"

	"backend/internal/platform"
)

func readName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Name string `json:"name"`
	}
	if !platform.ReadJSON(w, r, &req) {
		return "", false
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		platform.BadRequest(w, "нужно name")
		return "", false
	}
	return name, true
}

func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	name, ok := readName(w, r)
	if !ok {
		return
	}
	company, err := h.companyService.Create(platform.CurrentProfileID(r), name)
	platform.Respond(w, http.StatusCreated, company, err)
}

func (h *CompanyHandler) ListMyCompanies(w http.ResponseWriter, r *http.Request) {
	profileID := platform.CurrentProfileID(r)

	list, err := h.companyService.ListMyCompanies(profileID)
	platform.Respond(w, 200, list, err)
}

func (h *CompanyHandler) Rename(w http.ResponseWriter, r *http.Request, profileID, companyID int64) {
	name, ok := readName(w, r)
	if !ok {
		return
	}
	company, err := h.companyService.Rename(profileID, companyID, name)
	platform.Respond(w, 200, company, err)
}
