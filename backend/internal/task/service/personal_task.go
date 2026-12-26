package service

import (
	"database/sql"

	"backend/internal/task/models"
)

func (s *TaskService) CreatePersonalTask(profileID int64, title, description string) (*models.PersonalTask, error) {

	task := &models.PersonalTask{
		AuthorID:    profileID,
		Title:       title,
		Description: description,
	}
	err := s.personalTaskRepo.Create(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) ListPersonalTasks(profileID, beforeID int64, limit int) ([]*models.PersonalTask, error) {

	return s.personalTaskRepo.ListByAuthor(profileID, beforeID, limit)
}

func (s *TaskService) ListPersonalTasksByIDs(profileID int64, ids []int64) ([]*models.PersonalTask, error) {
	return s.personalTaskRepo.ListByIDs(profileID, ids)
}

func (s *TaskService) GetPersonalTask(profileID, taskID int64) (*models.PersonalTask, error) {

	task, err := s.personalTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.AuthorID != profileID {
		return nil, sql.ErrNoRows
	}

	return task, nil
}

func (s *TaskService) UpdatePersonalTask(profileID, taskID int64, title, description, status *string) (*models.PersonalTask, error) {

	task, err := s.personalTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.AuthorID != profileID {
		return nil, sql.ErrNoRows
	}

	if status != nil && *status != "new" && *status != "in_progress" && *status != "done" {
		return nil, ErrBadStatus
	}

	if title != nil {
		task.Title = *title
	}
	if description != nil {
		task.Description = *description
	}
	if status != nil {
		task.Status = *status
	}

	err = s.personalTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) DeletePersonalTask(profileID, taskID int64) error {

	_, err := s.GetPersonalTask(profileID, taskID)
	if err != nil {
		return err
	}

	return s.personalTaskRepo.Delete(taskID)
}
