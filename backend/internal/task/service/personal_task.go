package service

import (
	"database/sql"

	"backend/internal/task/models"
)

// Права на личные задачи: видит, меняет и удаляет только автор.
// Для остальных чужой задачи как будто нет — отвечаем «не найдено».

// Ставит личную задачу.
func (s *TaskService) CreatePersonalTask(profileID int64, title, description string) (*models.PersonalTask, error) {
	// сохраняем задачу в бд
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

// Возвращает свои личные задачи старше beforeID (0 — с самой новой), не больше limit.
func (s *TaskService) ListPersonalTasks(profileID, beforeID int64, limit int) ([]*models.PersonalTask, error) {
	// получаем личные задачи профиля
	return s.personalTaskRepo.ListByAuthor(profileID, beforeID, limit)
}

// Возвращает свои личные задачи с этими id одним запросом; чужих в ответе нет.
// Нужен списку «Сообщения».
func (s *TaskService) ListPersonalTasksByIDs(profileID int64, ids []int64) ([]*models.PersonalTask, error) {
	return s.personalTaskRepo.ListByIDs(profileID, ids)
}

// Возвращает свою личную задачу.
func (s *TaskService) GetPersonalTask(profileID, taskID int64) (*models.PersonalTask, error) {
	// получаем задачу по id
	task, err := s.personalTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// чужая — как будто её нет
	if task.AuthorID != profileID {
		return nil, sql.ErrNoRows
	}

	return task, nil
}

// Меняет название, описание и статус своей задачи.
// nil в поле — «не трогать».
func (s *TaskService) UpdatePersonalTask(profileID, taskID int64, title, description, status *string) (*models.PersonalTask, error) {
	// получаем задачу по id
	task, err := s.personalTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// чужая — как будто её нет
	if task.AuthorID != profileID {
		return nil, sql.ErrNoRows
	}

	// статус может быть только из набора
	if status != nil && *status != "new" && *status != "in_progress" && *status != "done" {
		return nil, ErrBadStatus
	}

	// меняем только переданные поля
	if title != nil {
		task.Title = *title
	}
	if description != nil {
		task.Description = *description
	}
	if status != nil {
		task.Status = *status
	}

	// сохраняем задачу в бд
	err = s.personalTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Удаляет свою личную задачу.
func (s *TaskService) DeletePersonalTask(profileID, taskID int64) error {
	// проверяем, что задача своя: чужую видно не должно
	_, err := s.GetPersonalTask(profileID, taskID)
	if err != nil {
		return err
	}

	// удаляем задачу из бд; её сообщения удалит фоновая чистка (internal/cleanup)
	return s.personalTaskRepo.Delete(taskID)
}
