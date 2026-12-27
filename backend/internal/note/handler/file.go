package handler

import (
	"bufio"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	filehandler "backend/internal/file/handler"
	"backend/internal/platform"
)

func (h *NoteHandler) Upload(w http.ResponseWriter, r *http.Request) {
	upload, err := filehandler.ReadUpload(r)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	if upload == nil {
		platform.BadRequest(w, "выберите файл")
		return
	}
	defer upload.Close()
	upload.Name = strings.TrimSpace(upload.Name)
	if !validName(upload.Name) {
		platform.BadRequest(w, "недопустимое имя файла (от 1 до 120 символов)")
		return
	}
	var folderID *int64
	if value := r.FormValue("folder_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			platform.BadRequest(w, "неверный folder_id")
			return
		}
		folderID = &id
	}
	note, err := h.repo.Upload(platform.CurrentProfileID(r), folderID, upload)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, note)
}

func (h *NoteHandler) Download(w http.ResponseWriter, r *http.Request) {
	id, err := platform.PathID(r, "id")
	if err != nil || id < 1 {
		platform.BadRequest(w, "неверный id")
		return
	}
	n, reader, err := h.repo.Download(platform.CurrentProfileID(r), id)
	if err != nil {
		platform.WriteError(w, err)
		return
	}
	defer reader.Close()
	// MinIO откладывает запрос до первого чтения. Проверяем ответ до
	// отправки заголовков, чтобы не выдать ошибку S3 за пустой файл.
	stream := bufio.NewReader(reader)
	if _, err := stream.Peek(1); err != nil && !(err == io.EOF && *n.FileSize == 0) {
		platform.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", *n.FileType)
	w.Header().Set("Content-Length", strconv.FormatInt(*n.FileSize, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": n.Filename}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	io.Copy(w, stream)
}
