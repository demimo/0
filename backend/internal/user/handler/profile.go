package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {

	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	profile, err := h.userService.GetProfile(id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) ListProfiles(w http.ResponseWriter, r *http.Request) {

	ids := []int64{}
	for _, text := range strings.Split(r.URL.Query().Get("ids"), ",") {
		if text == "" {
			continue
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			platform.BadRequest(w, "неверный ids")
			return
		}
		ids = append(ids, id)
	}

	if len(ids) > 1000 {
		platform.BadRequest(w, "не больше 1000 id за раз")
		return
	}

	list, err := h.userService.ListProfiles(ids)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, list)
}

func (h *UserHandler) GetProfileBySecretCode(w http.ResponseWriter, r *http.Request) {

	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		platform.BadRequest(w, "нужен code")
		return
	}

	profile, err := h.userService.GetProfileBySecretCode(code)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)

	profile, err := h.userService.GetMyProfile(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {

	var req struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	if req.DisplayName != nil {
		name := strings.TrimSpace(*req.DisplayName)
		if name == "" {
			platform.BadRequest(w, "display_name не может быть пустым")
			return
		}
	}

	accountID := platform.CurrentAccountID(r)

	profile, err := h.userService.UpdateProfile(accountID, req.DisplayName, req.Bio)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) SetAvatar(w http.ResponseWriter, r *http.Request) {
	upload, err := filehandler.ReadUpload(r)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	if upload == nil {
		platform.BadRequest(w, "нужна картинка в поле file")
		return
	}
	defer upload.Close()

	accountID := platform.CurrentAccountID(r)

	profile, err := h.userService.SetAvatar(accountID, *upload)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {

	accountID := platform.CurrentAccountID(r)

	profile, err := h.userService.DeleteAvatar(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	platform.WriteJSON(w, 200, profile)
}

func (h *UserHandler) GetAvatar(w http.ResponseWriter, r *http.Request) {

	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	contentType, file, err := h.userService.GetAvatar(id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	io.Copy(w, file)
}
