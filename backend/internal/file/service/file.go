package service

import (
	"database/sql"
	"errors"
	"time"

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

func (s *FileService) ReserveObject(tx *sql.Tx, key string) error {
	return s.fileRepo.ReserveObject(tx, key)
}

func (s *FileService) CreateObject(tx *sql.Tx, file *models.File, copyOf *int64) error {
	return s.fileRepo.Create(tx, file, copyOf)
}

func (s *FileService) ReplaceObject(tx *sql.Tx, file *models.File, oldKey string) error {
	if err := s.fileRepo.Replace(tx, file); err != nil {
		return err
	}
	return s.Retire(tx, []string{oldKey})
}

func (s *FileService) GetByID(id int64) (*models.File, error) {
	return s.fileRepo.GetByID(id)
}

func (s *FileService) ListByIDs(ids []int64) (map[int64]*models.File, error) {
	return s.fileRepo.ListByIDs(ids)
}

func (s *FileService) DownloadURL(id int64) (string, error) {
	file, err := s.GetByID(id)
	if err != nil {
		return "", err
	}
	return s.storage.DownloadURL(file.Key, file.Name)
}

func (s *FileService) Release(tx *sql.Tx, ids []int64) error {
	return s.fileRepo.Release(tx, ids)
}

func (s *FileService) Retire(tx *sql.Tx, keys []string) error {
	return s.fileRepo.Retire(tx, keys)
}

func (s *FileService) Cleanup(before time.Time) error {
	return errors.Join(
		s.fileRepo.ExpireUploads(before),
		s.fileRepo.RetireUnused(before),
		s.fileRepo.DeleteRetired(before, s.storage.Delete),
	)
}
