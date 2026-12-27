package service

import (
	"errors"

	companyservice "backend/internal/company/service"
	"backend/internal/task/models"
)

func (s *TaskService) CreateCompanyTask(profileID, companyID, responsibleID int64, title, description string) (*models.CompanyTask, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	_, err = s.companyService.GetMember(responsibleID, companyID)
	if errors.Is(err, companyservice.ErrNotMember) {
		return nil, ErrResponsibleNotMember
	}
	if err != nil {
		return nil, err
	}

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

func (s *TaskService) ListCompanyTasks(profileID, companyID, beforeID int64, limit int) ([]*models.CompanyTask, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	return s.companyTaskRepo.ListByCompany(companyID, beforeID, limit)
}

func (s *TaskService) ListCompanyTasksByIDs(ids []int64) ([]*models.CompanyTask, error) {
	return s.companyTaskRepo.ListByIDs(ids)
}

func (s *TaskService) ListMyCompanyTaskIDs(profileID int64) ([]int64, error) {
	return s.companyTaskRepo.ListIDsByPerson(profileID)
}

func (s *TaskService) GetCompanyTask(profileID, taskID int64) (*models.CompanyTask, error) {

	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	_, err = s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) UpdateCompanyTask(profileID, taskID int64, title, description, status *string) (*models.CompanyTask, error) {

	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	if profileID != task.AuthorID && profileID != task.ResponsibleID && !member.IsAdmin() {
		return nil, ErrNotParticipant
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

	err = s.companyTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) ChangeResponsible(profileID, taskID, responsibleID int64) (*models.CompanyTask, error) {

	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return nil, err
	}

	if profileID != task.AuthorID && profileID != task.ResponsibleID && !member.IsAdmin() {
		return nil, ErrNotParticipant
	}

	_, err = s.companyService.GetMember(responsibleID, task.CompanyID)
	if errors.Is(err, companyservice.ErrNotMember) {
		return nil, ErrResponsibleNotMember
	}
	if err != nil {
		return nil, err
	}

	task.ResponsibleID = responsibleID
	err = s.companyTaskRepo.Update(task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) DeleteCompanyTask(profileID, taskID int64) error {

	task, err := s.companyTaskRepo.GetByID(taskID)
	if err != nil {
		return err
	}

	member, err := s.companyService.GetMember(profileID, task.CompanyID)
	if err != nil {
		return err
	}

	if !member.IsAdmin() {
		return companyservice.ErrForbidden
	}

	return s.companyTaskRepo.Delete(taskID, s.messages.DeleteCompanyTaskMessages)
}
