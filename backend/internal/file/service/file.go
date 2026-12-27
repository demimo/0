package service

import (
	"database/sql"
	"errors"
	"io"

	"backend/internal/file/models"
	"backend/internal/file/repository"
)

func (s *FileService) CheckSpace(tx *sql.Tx, authorID, delta int64) error {
	if delta <= 0 {
		return nil
	}
	used, err := repository.UsageForUpdate(tx, authorID)
	if err != nil {
		return err
	}
	if delta > s.quota-used {
		return quotaExceeded(used, s.quota)
	}
	return nil
}

func (s *FileService) Usage(authorID int64) (used, quota int64, err error) {
	used, err = s.fileRepo.Usage(authorID)
	return used, s.quota, err
}

func (s *FileService) Save(authorID int64, upload models.Upload) (*models.File, error) {
	return s.SaveLinked(authorID, upload, nil)
}

// Ссылка и файл становятся видны фоновой очистке одновременно.
func (s *FileService) SaveLinked(authorID int64, upload models.Upload, link func(*sql.Tx, *models.File) error) (*models.File, error) {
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
	}, link)
	if err != nil {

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

func (s *FileService) DeleteObject(key string) error {
	return s.storage.Delete(key)
}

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
