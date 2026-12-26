package service

import (
	"errors"
	"io"

	"backend/internal/file/models"
)

// Usage возвращает занятое место и квоту профиля в байтах.
func (s *FileService) Usage(authorID int64) (used, quota int64, err error) {
	used, err = s.fileRepo.Usage(authorID)
	return used, s.quota, err
}

func (s *FileService) Save(authorID int64, upload models.Upload) (*models.File, error) {
	if upload.Reader == nil || upload.Size < 0 {
		return nil, ErrInvalidUpload
	}

	file := &models.File{
		Name:     upload.Name,
		Type:     upload.Type,
		Size:     upload.Size,
		AuthorID: authorID,
	}
	err := s.fileRepo.Create(file, func(used int64) (string, error) {
		if upload.Size > s.quota-used {
			return "", quotaExceeded(used, s.quota)
		}
		return s.storage.Put(upload.Reader, upload.Size, upload.Type)
	})
	if err != nil {
		// Байты уже загружены, но запись в БД не удалась.
		if file.Key != "" {
			err = errors.Join(err, s.storage.Delete(file.Key))
		}
		return nil, err
	}
	return file, nil
}

func (s *FileService) GetByID(id int64) (*models.File, error) {
	return s.fileRepo.GetByID(id)
}

func (s *FileService) ListByIDs(ids []int64) (map[int64]*models.File, error) {
	return s.fileRepo.ListByIDs(ids)
}

// Open возвращает метаданные и поток для чтения. Вызывающий закрывает поток.
func (s *FileService) Open(id int64) (*models.File, io.ReadCloser, error) {
	file, err := s.GetByID(id)
	if err != nil {
		return nil, nil, err
	}
	reader, err := s.storage.Get(file.Key)
	if err != nil {
		return nil, nil, err
	}
	return file, reader, nil
}

// Delete удаляет файлы, на которые больше нет ссылок. Если хранилище недоступно,
// запись с ключом останется в БД для повторной попытки при следующей чистке.
func (s *FileService) Delete(ids []int64) error {
	files, err := s.ListByIDs(ids)
	if err != nil {
		return err
	}

	deleted := make([]int64, 0, len(files))
	var firstErr error
	for id, file := range files {
		if err := s.storage.Delete(file.Key); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		deleted = append(deleted, id)
	}
	return errors.Join(firstErr, s.fileRepo.Delete(deleted))
}
