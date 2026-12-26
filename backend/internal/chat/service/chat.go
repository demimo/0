package service

import (
	"sort"

	"backend/internal/chat/models"
	taskmodels "backend/internal/task/models"
)

// Возвращает все переписки профиля для списка «Сообщения», свежие первыми:
//   - общие чаты всех его компаний, даже пустые;
//   - обсуждения задач компаний, где он постановщик, ответственный или писал сам;
//   - обсуждения его личных задач;
//   - личные переписки с другими пользователями.
//
// Обсуждения задач без сообщений не попадают.
func (s *ChatService) ListChats(profileID int64) ([]*models.Chat, error) {
	chats := []*models.Chat{}

	// общие чаты компаний; названия компаний запоминаем для задач
	companies, err := s.companyService.ListMyCompanies(profileID)
	if err != nil {
		return nil, err
	}
	companyNames := map[int64]string{}
	for _, c := range companies {
		companyNames[c.ID] = c.Name
		chat := &models.Chat{Kind: "company", ID: c.ID, Title: c.Name}

		// последнее сообщение; в пустом чате его нет
		lasts, err := s.companyMessageRepo.List(c.ID, 0, 0, 1)
		if err != nil {
			return nil, err
		}
		if len(lasts) == 1 {
			last := lasts[0]
			chat.LastAuthorID = &last.AuthorID
			chat.LastText = last.Text
			chat.LastFileID = last.FileID
			chat.LastAt = &last.CreatedAt
		}

		chats = append(chats, chat)
	}

	// обсуждения задач компаний: где профиль постановщик или ответственный, и где писал сам
	taskIDs, err := s.taskService.ListMyCompanyTaskIDs(profileID)
	if err != nil {
		return nil, err
	}
	taskLasts, err := s.companyTaskMessageRepo.ListLast(taskIDs, profileID)
	if err != nil {
		return nil, err
	}

	// сами задачи — одним запросом
	lastTaskIDs := []int64{}
	for _, last := range taskLasts {
		lastTaskIDs = append(lastTaskIDs, last.TaskID)
	}
	tasks, err := s.taskService.ListCompanyTasksByIDs(lastTaskIDs)
	if err != nil {
		return nil, err
	}
	companyTasks := map[int64]*taskmodels.CompanyTask{}
	for _, t := range tasks {
		companyTasks[t.ID] = t
	}

	for _, last := range taskLasts {
		// задача удалена или профиль больше не в её компании — не показываем
		task := companyTasks[last.TaskID]
		if task == nil {
			continue
		}
		_, member := companyNames[task.CompanyID]
		if !member {
			continue
		}

		chats = append(chats, &models.Chat{
			Kind:         "company_task",
			ID:           task.ID,
			Title:        task.Title,
			Subtitle:     companyNames[task.CompanyID],
			LastAuthorID: &last.AuthorID,
			LastText:     last.Text,
			LastFileID:   last.FileID,
			LastAt:       &last.CreatedAt,
		})
	}

	// обсуждения личных задач
	personalLasts, err := s.personalTaskMessageRepo.ListLast(profileID)
	if err != nil {
		return nil, err
	}

	// сами задачи — одним запросом
	lastPersonalIDs := []int64{}
	for _, last := range personalLasts {
		lastPersonalIDs = append(lastPersonalIDs, last.TaskID)
	}
	personal, err := s.taskService.ListPersonalTasksByIDs(profileID, lastPersonalIDs)
	if err != nil {
		return nil, err
	}
	personalTasks := map[int64]*taskmodels.PersonalTask{}
	for _, t := range personal {
		personalTasks[t.ID] = t
	}

	for _, last := range personalLasts {
		// задача удалена, а сообщения ещё не убрала чистка — не показываем
		task := personalTasks[last.TaskID]
		if task == nil {
			continue
		}

		chats = append(chats, &models.Chat{
			Kind:         "personal_task",
			ID:           task.ID,
			Title:        task.Title,
			LastAuthorID: &last.AuthorID,
			LastText:     last.Text,
			LastFileID:   last.FileID,
			LastAt:       &last.CreatedAt,
		})
	}

	// личные переписки; id переписки — id собеседника
	directLasts, err := s.directMessageRepo.ListLast(profileID)
	if err != nil {
		return nil, err
	}

	// собеседник — тот из двоих, кто не я; их профили — одним запросом
	partnerIDs := []int64{}
	for _, last := range directLasts {
		partnerIDs = append(partnerIDs, last.AuthorID+last.RecipientID-profileID)
	}
	partners, err := s.userService.ListProfiles(partnerIDs)
	if err != nil {
		return nil, err
	}
	partnerNames := map[int64]string{}
	for _, p := range partners {
		partnerNames[p.ID] = p.DisplayName
	}

	for _, last := range directLasts {
		partnerID := last.AuthorID + last.RecipientID - profileID

		// имя собеседника; удалил аккаунт — переписка остаётся
		title, found := partnerNames[partnerID]
		if !found {
			title = "Удалённый пользователь"
		}

		chats = append(chats, &models.Chat{
			Kind:         "direct",
			ID:           partnerID,
			Title:        title,
			LastAuthorID: &last.AuthorID,
			LastText:     last.Text,
			LastFileID:   last.FileID,
			LastAt:       &last.CreatedAt,
		})
	}

	// Имена последних вложений всех видимых переписок получаем одним запросом.
	if err := loadAttachments(s.fileService, chats); err != nil {
		return nil, err
	}

	// свежие первыми; пустые чаты — в конце
	sort.SliceStable(chats, func(i, j int) bool {
		if chats[i].LastAt == nil {
			return false
		}
		if chats[j].LastAt == nil {
			return true
		}
		return chats[i].LastAt.After(*chats[j].LastAt)
	})

	return chats, nil
}
