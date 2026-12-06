package service

import (
	"errors"

	companyservice "backend/internal/company/service"
	"backend/internal/task/models"
)

// Права на задачи компании:
//   - любой участник компании: смотреть задачи, создавать;
//   - постановщик, ответственный, владелец и админ: менять название, описание, статус и ответственного;
//   - владелец и админ: удалять.

// Ставит задачу в компании. Любой участник.
// Ответственный тоже должен быть участником компании.
func (s *TaskService) CreateCompanyTask(profileID, companyID, responsibleID int64, title, description string) (*models.CompanyTask, error) {
	// проверяем, что постановщик — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// проверяем, что ответственный — участник компании
	_, err = s.companyService.GetMember(responsibleID, companyID)
	if errors.Is(err, companyservice.ErrNotMember) {
		return nil, ErrResponsibleNotMember
	}
	if err != nil {
		return nil, err
	}

	// сохраняем задачу в бд
	task := &models.CompanyTask{
		CompanyID:     companyID,
		AuthorID:      profileID,
		ResponsibleID: responsibleID,
		Title:         title,
		Description:   description,
	}
	err = s.companyTaskRepo.Create(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Возвращает задачи компании старше beforeID (0 — с самой новой), не больше limit. Любой участник.
func (s *TaskService) ListCompanyTasks(profileID, companyID, beforeID int64, limit int) ([]*models.CompanyTask, error) {
	// проверяем, что профиль — участник компании
	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	// получаем задачи компании
	return s.companyTaskRepo.ListByCompany(companyID, beforeID, limit)
}

// Возвращает задачи компаний с этими id одним запросом. Права не проверяет —
// вызывающий сам оставляет задачи только тех компаний, где профиль участник.
// Нужен списку «Сообщения».
func (s *TaskService) ListCompanyTasksByIDs(ids []int64) ([]*models.CompanyTask, error) {
	return s.companyTaskRepo.ListByIDs(ids)
}

// Возвращает id задач всех компаний, где профиль — постановщик или ответственный.
// Нужен модулю сообщений, чтобы показать обсуждения «моих» задач.
func (s *TaskService) ListMyCompanyTaskIDs(profileID int64) ([]int64, error) {
	return s.companyTaskRepo.ListIDsByPerson(profileID)
}

// Возвращает задачу компании. Любой участник компании.
func (s *TaskService) GetCompanyTask(profileID, taskID int64) (*models.CompanyTask, error) {
	// получаем задачу по id
	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// проверяем, что профиль — участник компании задачи
	_, err = s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Меняет название, описание и статус.
// Постановщик, ответственный, владелец и админ. nil в поле — «не трогать».
func (s *TaskService) UpdateCompanyTask(profileID, taskID int64, title, description, status *string) (*models.CompanyTask, error) {
	// получаем задачу по id
	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// получаем участника компании задачи — у него роль
	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	// менять могут постановщик, ответственный, владелец и админ
	if profileID != task.AuthorID && profileID != task.ResponsibleID && !member.IsAdmin() {
		return nil, ErrNotParticipant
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
	err = s.companyTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Назначает другого ответственного. Постановщик, ответственный, владелец и админ.
// Новый ответственный тоже должен быть участником компании.
func (s *TaskService) ChangeResponsible(profileID, taskID, responsibleID int64) (*models.CompanyTask, error) {
	// получаем задачу по id
	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// получаем участника компании задачи — у него роль
	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	// менять ответственного могут постановщик, ответственный, владелец и админ
	if profileID != task.AuthorID && profileID != task.ResponsibleID && !member.IsAdmin() {
		return nil, ErrNotParticipant
	}

	// проверяем, что новый ответственный — участник компании
	_, err = s.companyService.GetMember(responsibleID, task.CompanyID)
	if errors.Is(err, companyservice.ErrNotMember) {
		return nil, ErrResponsibleNotMember
	}
	if err != nil {
		return nil, err
	}

	// сохраняем нового ответственного в бд
	task.ResponsibleID = responsibleID
	err = s.companyTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Удаляет задачу. Только владелец и админ.
// Её сообщения удалит фоновая чистка (internal/cleanup).
func (s *TaskService) DeleteCompanyTask(profileID, taskID int64) error {
	// получаем задачу по id
	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return err
	}

	// получаем участника компании задачи — у него роль
	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return err
	}

	// удалять может только владелец или админ
	if !member.IsAdmin() {
		return companyservice.ErrForbidden
	}

	// удаляем задачу из бд
	return s.companyTaskRepo.Delete(taskID)
}
