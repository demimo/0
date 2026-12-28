package service

import (
	"database/sql"

	"backend/internal/task/models"
)

func (s *TaskService) CreatePersonalTask(profileID int64, title, description string) (*models.Task, error) {

	task := &models.Task{
		AuthorID:    profileID,
		Title:       title,
		Description: description,
	}
	return task, s.personalTaskRepo.Create(task)
}

func (s *TaskService) ListPersonalTasks(profileID, beforeID int64, limit int) ([]*models.Task, error) {

	return s.personalTaskRepo.ListByAuthor(profileID, beforeID, limit)
}

func (s *TaskService) GetPersonalTask(profileID, taskID int64) (*models.Task, error) {

	task, err := s.personalTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.AuthorID != profileID {
		return nil, sql.ErrNoRows
	}

	return task, nil
}

func (s *TaskService) UpdatePersonalTask(profileID, taskID int64, changes models.Changes) (*models.Task, error) {
	task, err := s.GetPersonalTask(profileID, taskID)
	if err != nil {
		return nil, err
	}
	return updateTask(task, changes, s.personalTaskRepo.Update)
}

func (s *TaskService) DeletePersonalTask(profileID, taskID int64) error {

	_, err := s.GetPersonalTask(profileID, taskID)
	if err != nil {
		return err
	}

	return s.personalTaskRepo.Delete(taskID, s.messages.DeletePersonalTaskMessages)
}
