package service

import (
	"database/sql"
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/file/models"
	"backend/internal/platform"
	"backend/internal/platform/random"
)

const uploadTTL = 10 * time.Minute

func (s *FileService) PrepareUpload(authorID int64, u models.Upload) (*models.UploadTicket, error) {
	u.Name = strings.TrimSpace(u.Name)
	contentType, _, err := mime.ParseMediaType(u.Type)
	if u.Size < 0 || u.Name == "" || u.Name == "." || u.Name == ".." ||
		utf8.RuneCountInString(u.Name) > 255 || strings.ContainsAny(u.Name, "/\\\r\n\x00") ||
		err != nil || !strings.Contains(contentType, "/") || len(u.Type) > 255 || strings.ContainsAny(u.Type, "\r\n\x00") {
		return nil, ErrInvalidUpload
	}
	if u.Size > s.maxUpload {
		return nil, platform.NewError(http.StatusRequestEntityTooLarge, "файл слишком большой")
	}
	u.ID, err = random.Token(24)
	if err != nil {
		return nil, err
	}
	url, err := s.storage.UploadURL(u.Key(), u.Type, u.Size, uploadTTL)
	if err != nil {
		return nil, err
	}
	expires := time.Now().Add(uploadTTL)
	// Временные данные ограничиваем отдельно: при редактировании
	// можно заменить файл на меньший даже при полностью занятом диске.
	err = s.fileRepo.ReserveUpload(authorID, u, expires, func(pending int64, count int) error {
		if u.Size > s.quota-pending {
			return platform.NewError(http.StatusRequestEntityTooLarge, "недостаточно места для загрузки")
		}
		if count >= 100 {
			return platform.NewError(http.StatusTooManyRequests, "слишком много незавершённых загрузок")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &models.UploadTicket{ID: u.ID, URL: url, ExpiresAt: expires}, nil
}

func (s *FileService) ClaimUpload(tx *sql.Tx, authorID int64, id string) (*models.Upload, error) {
	if id == "" {
		return nil, ErrInvalidUpload
	}
	return s.fileRepo.ClaimUpload(tx, authorID, id)
}

func (s *FileService) StoreUpload(u *models.Upload, key string) error {
	size, contentType, err := s.storage.CopyUpload(u.Key(), key)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrInvalidUpload
	}
	if err != nil {
		return err
	}
	if size != u.Size || contentType != u.Type {
		return ErrInvalidUpload
	}
	return nil
}

func (s *FileService) SaveLinked(authorID int64, uploadID string, link func(*sql.Tx, *models.File) error) error {
	return s.fileRepo.InTx(func(tx *sql.Tx) error {
		u, err := s.ClaimUpload(tx, authorID, uploadID)
		if err != nil {
			return err
		}
		if err := s.CheckSpace(tx, authorID, u.Size); err != nil {
			return err
		}
		key, err := random.Token(24)
		if err != nil {
			return err
		}
		if err := s.ReserveObject(tx, key); err != nil {
			return err
		}
		if err := s.StoreUpload(u, key); err != nil {
			return err
		}
		file := &models.File{Key: key, Name: u.Name, Type: u.Type, Size: u.Size, AuthorID: authorID}
		if err := s.CreateObject(tx, file, nil); err != nil {
			return err
		}
		return link(tx, file)
	})
}
