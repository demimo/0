package service

import (
	"io"

	"backend/internal/file/repository"
)

type Storage interface {
	Put(reader io.Reader, size int64, contentType string) (string, error)
	Get(key string) (io.ReadCloser, error)
	Delete(key string) error
}

type FileService struct {
	fileRepo *repository.FileRepo
	storage  Storage
	quota    int64
}

func NewFileService(fileRepo *repository.FileRepo, storage Storage, quota int64) *FileService {
	return &FileService{fileRepo: fileRepo, storage: storage, quota: quota}
}
