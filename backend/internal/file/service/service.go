package service

import (
	"io"

	"backend/internal/file/repository"
)

// Storage хранит байты файлов по ключу.
type Storage interface {
	Put(reader io.Reader, size int64, contentType string) (string, error)
	Get(key string) (io.ReadCloser, error)
	Delete(key string) error
}

// FileService управляет файлами и квотой профиля. Доступ проверяет модуль,
// которому принадлежит сообщение, аватар или другая ссылка на файл.
type FileService struct {
	fileRepo *repository.FileRepo
	storage  Storage
	quota    int64
}

func NewFileService(fileRepo *repository.FileRepo, storage Storage, quota int64) *FileService {
	return &FileService{fileRepo: fileRepo, storage: storage, quota: quota}
}
