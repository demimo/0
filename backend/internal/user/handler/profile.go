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

// GET /profiles/{id}: любой профиль, профили публичные.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// получаем id профиля из пути
	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// вызываем сервис
	profile, err := h.userService.GetProfile(id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём профиль
	platform.WriteJSON(w, 200, profile)
}

// GET /profiles?ids=1,2,3: несколько профилей одним запросом, профили публичные.
// Удалённых в ответе нет. За раз — не больше 1000 id.
func (h *UserHandler) ListProfiles(w http.ResponseWriter, r *http.Request) {
	// читаем id через запятую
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

	// слишком длинный список не принимаем
	if len(ids) > 1000 {
		platform.BadRequest(w, "не больше 1000 id за раз")
		return
	}

	// вызываем сервис
	list, err := h.userService.ListProfiles(ids)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём профили
	platform.WriteJSON(w, 200, list)
}

// GET /profiles/by-code?code=КОД: найти пользователя по его секретному коду.
func (h *UserHandler) GetProfileBySecretCode(w http.ResponseWriter, r *http.Request) {
	// получаем код из запроса
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		platform.BadRequest(w, "нужен code")
		return
	}

	// вызываем сервис
	profile, err := h.userService.GetProfileBySecretCode(code)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём найденный профиль
	platform.WriteJSON(w, 200, profile)
}

// GET /me/profile: свой профиль.
func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	profile, err := h.userService.GetMyProfile(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём профиль
	platform.WriteJSON(w, 200, profile)
}

// PUT /me/profile: меняет свой профиль.
// Поля, которых нет в запросе, не меняются.
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// читаем тело запроса; nil — поле не прислали
	var req struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		platform.BadRequest(w, "неверный JSON")
		return
	}

	// имя нельзя сделать пустым
	if req.DisplayName != nil {
		name := strings.TrimSpace(*req.DisplayName)
		if name == "" {
			platform.BadRequest(w, "display_name не может быть пустым")
			return
		}
	}

	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	profile, err := h.userService.UpdateProfile(accountID, req.DisplayName, req.Bio)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём обновлённый профиль
	platform.WriteJSON(w, 200, profile)
}

// PUT /me/avatar: поставить аватар. Картинка приходит формой multipart/form-data в поле file.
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

	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	profile, err := h.userService.SetAvatar(accountID, *upload)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём профиль с новым аватаром
	platform.WriteJSON(w, 200, profile)
}

// DELETE /me/avatar: убрать аватар.
func (h *UserHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	// узнаём, кто отправил запрос
	accountID := platform.CurrentAccountID(r)

	// вызываем сервис
	profile, err := h.userService.DeleteAvatar(accountID)
	if err != nil {
		platform.WriteError(w, err)
		return
	}

	// отдаём профиль без аватара
	platform.WriteJSON(w, 200, profile)
}

// GET /profiles/{id}/avatar: картинка аватара любого профиля.
// В адрес фронтенд добавляет ?v=avatar_id: у нового аватара новый адрес,
// поэтому браузеру можно надолго запоминать картинку.
func (h *UserHandler) GetAvatar(w http.ResponseWriter, r *http.Request) {
	// получаем id профиля из пути
	id, err := platform.PathID(r, "id")
	if err != nil {
		platform.BadRequest(w, "неверный id")
		return
	}

	// вызываем сервис
	contentType, file, err := h.userService.GetAvatar(id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer file.Close()

	// отдаём картинку; браузер запоминает её на год
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	io.Copy(w, file)
}
