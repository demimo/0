package service

import (
	"time"

	"backend/internal/file/repository"
)

type Storage interface {
	UploadURL(key, contentType string, size int64, ttl time.Duration) (string, error)
	DownloadURL(key, name string) (string, error)
	CopyUpload(from, to string) (int64, string, error)
	Delete(key string) error
}

type FileService struct {
	fileRepo  *repository.FileRepo
	storage   Storage
	quota     int64
	maxUpload int64
}

func NewFileService(fileRepo *repository.FileRepo, storage Storage, quota, maxUpload int64) *FileService {
	return &FileService{fileRepo: fileRepo, storage: storage, quota: quota, maxUpload: maxUpload}
}
