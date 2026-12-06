package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestCompanyChat(t *testing.T) {
	owner, companyID, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	path := fmt.Sprintf("/companies/%d/messages", companyID)

	// участники пишут, пустое сообщение не принимается
	first := owner.do("POST", path, map[string]string{"text": "Всем привет"})
	expect(t, "владелец пишет", first, http.StatusCreated)
	expect(t, "участник пишет", user.do("POST", path, map[string]string{"text": "Привет!"}), http.StatusCreated)
	expect(t, "пустое", user.do("POST", path, map[string]string{"text": "  "}), http.StatusBadRequest)

	// все сообщения по порядку
	all := user.do("GET", path, nil)
	expect(t, "чтение", all, http.StatusOK)
	if len(all.list) != 2 || all.list[0].(map[string]any)["text"] != "Всем привет" {
		t.Fatalf("сообщения %v", all.list)
	}

	// ?after_id= — только новее указанного: так экран догружает новые
	firstID := int64(first.body["id"].(float64))
	newer := user.do("GET", fmt.Sprintf("%s?after_id=%d", path, firstID), nil)
	if len(newer.list) != 1 || newer.list[0].(map[string]any)["text"] != "Привет!" {
		t.Fatalf("после первого %v", newer.list)
	}

	// посторонний не читает и не пишет
	stranger, _ := register(t)
	expect(t, "посторонний читает", stranger.do("GET", path, nil), http.StatusForbidden)
	expect(t, "посторонний пишет", stranger.do("POST", path, map[string]string{"text": "x"}), http.StatusForbidden)

	// после удаления компании её чата нет
	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)
	expect(t, "чат после удаления", owner.do("GET", path, nil), http.StatusForbidden)
}

func TestTaskChat(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d/messages", taskID)

	// в задаче пишут все, кто её видит: участники компании
	expect(t, "ответственный пишет", worker.do("POST", path, map[string]string{"text": "Взял в работу"}), http.StatusCreated)
	expect(t, "владелец пишет", owner.do("POST", path, map[string]string{"text": "Отлично"}), http.StatusCreated)
	list := author.do("GET", path, nil)
	expect(t, "чтение", list, http.StatusOK)
	if len(list.list) != 2 {
		t.Fatalf("сообщений %d, ожидали 2", len(list.list))
	}

	// посторонний — нет
	stranger, _ := register(t)
	expect(t, "посторонний", stranger.do("GET", path, nil), http.StatusForbidden)

	// личную задачу обсуждает только автор, для чужих её нет
	personal := author.do("POST", "/me/tasks", map[string]string{"title": "Личное"})
	personalID := int64(personal.body["id"].(float64))
	personalPath := fmt.Sprintf("/personal-tasks/%d/messages", personalID)
	expect(t, "автор пишет в личную", author.do("POST", personalPath, map[string]string{"text": "сообщение"}), http.StatusCreated)
	expect(t, "чужой читает личную", worker.do("GET", personalPath, nil), http.StatusNotFound)

	// у личной задачи свои id: сообщение не попало в задачу компании с тем же номером
	if len(author.do("GET", personalPath, nil).list) != 1 {
		t.Fatal("заметок в личной задаче не одна")
	}

	// после удаления задачи её сообщений нет
	expect(t, "удаление задачи", owner.do("DELETE", fmt.Sprintf("/company-tasks/%d", taskID), nil), http.StatusNoContent)
	expect(t, "чат после удаления", owner.do("GET", path, nil), http.StatusNotFound)
}

func TestDeleteOwnerRemovesCompany(t *testing.T) {
	owner, companyID, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	company := fmt.Sprintf("/companies/%d", companyID)
	expect(t, "компания до удаления владельца", user.do("GET", company, nil), http.StatusOK)

	// владелец удаляет аккаунт
	expect(t, "удаление аккаунта", owner.do("DELETE", "/me", nil), http.StatusNoContent)

	// компанию без владельца удаляет фоновая чистка — она пропадает из списка компаний участника
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	deadline := time.Now().Add(3*interval + 5*time.Second)
	list := user.do("GET", "/companies", nil).list
	for len(list) != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Second)
		list = user.do("GET", "/companies", nil).list
	}
	if len(list) != 0 {
		t.Fatalf("компания без владельца не удалена: %v", list)
	}
}

func TestDeleteCompanyRemovesTasks(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	worker.do("POST", fmt.Sprintf("/company-tasks/%d/messages", taskID), map[string]string{"text": "x"})

	// личная задача участника не связана с компанией
	personal := worker.do("POST", "/me/tasks", map[string]string{"title": "Своё"})

	// владелец удаляет компанию
	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)

	// задачу компании удаляет фоновая чистка; до неё задача недоступна (403), после — удалена (404)
	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	deadline := time.Now().Add(2*interval + 5*time.Second)
	task := owner.do("GET", fmt.Sprintf("/company-tasks/%d", taskID), nil)
	for task.status != http.StatusNotFound && time.Now().Before(deadline) {
		time.Sleep(time.Second)
		task = owner.do("GET", fmt.Sprintf("/company-tasks/%d", taskID), nil)
	}
	expect(t, "задача после удаления", task, http.StatusNotFound)

	// личная задача участника осталась
	expect(t, "личная задача", worker.do("GET", fmt.Sprintf("/personal-tasks/%d", int64(personal.body["id"].(float64))), nil), http.StatusOK)
}
