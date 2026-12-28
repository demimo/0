package service

import (
	"errors"

	companyservice "backend/internal/company/service"
	"backend/internal/task/models"
)

func (s *TaskService) CreateCompanyTask(profileID, companyID, responsibleID int64, title, description string) (*models.Task, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	if err := s.checkResponsible(responsibleID, companyID); err != nil {
		return nil, err
	}

	task := &models.Task{
		CompanyID:     companyID,
		AuthorID:      profileID,
		ResponsibleID: responsibleID,
		Title:         title,
		Description:   description,
	}
	return task, s.companyTaskRepo.Create(task)
}

func (s *TaskService) ListCompanyTasks(profileID, companyID, beforeID int64, limit int) ([]*models.Task, error) {

	_, err := s.companyService.GetMember(profileID, companyID)
	if err != nil {
		return nil, err
	}

	return s.companyTaskRepo.ListByCompany(companyID, beforeID, limit)
}

func (s *TaskService) GetCompanyTask(profileID, taskID int64) (*models.Task, error) {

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

func (s *TaskService) editableCompanyTask(profileID, taskID int64) (*models.Task, error) {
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
	return task, nil
}

func (s *TaskService) UpdateCompanyTask(profileID, taskID int64, changes models.Changes) (*models.Task, error) {
	task, err := s.editableCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}
	return updateTask(task, changes, s.companyTaskRepo.Update)
}

func (s *TaskService) checkResponsible(profileID, companyID int64) error {
	_, err := s.companyService.GetMember(profileID, companyID)
	if errors.Is(err, companyservice.ErrNotMember) {
		return ErrResponsibleNotMember
	}
	return err
}

func (s *TaskService) ChangeResponsible(profileID, taskID, responsibleID int64) (*models.Task, error) {
	task, err := s.editableCompanyTask(profileID, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.checkResponsible(responsibleID, task.CompanyID); err != nil {
		return nil, err
	}
	task.ResponsibleID = responsibleID
	return task, s.companyTaskRepo.Update(task)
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
