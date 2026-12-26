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

	first := owner.do("POST", path, map[string]string{"text": "Всем привет"})
	expect(t, "владелец пишет", first, http.StatusCreated)
	expect(t, "участник пишет", user.do("POST", path, map[string]string{"text": "Привет!"}), http.StatusCreated)
	expect(t, "пустое", user.do("POST", path, map[string]string{"text": "  "}), http.StatusBadRequest)

	all := user.do("GET", path, nil)
	expect(t, "чтение", all, http.StatusOK)
	if len(all.list) != 2 || all.list[0].(map[string]any)["text"] != "Всем привет" {
		t.Fatalf("сообщения %v", all.list)
	}

	firstID := int64(first.body["id"].(float64))
	newer := user.do("GET", fmt.Sprintf("%s?after_id=%d", path, firstID), nil)
	if len(newer.list) != 1 || newer.list[0].(map[string]any)["text"] != "Привет!" {
		t.Fatalf("после первого %v", newer.list)
	}

	stranger, _ := register(t)
	expect(t, "посторонний читает", stranger.do("GET", path, nil), http.StatusForbidden)
	expect(t, "посторонний пишет", stranger.do("POST", path, map[string]string{"text": "x"}), http.StatusForbidden)

	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)
	expect(t, "чат после удаления", owner.do("GET", path, nil), http.StatusForbidden)
}

func TestTaskChat(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	taskID := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d/messages", taskID)

	expect(t, "ответственный пишет", worker.do("POST", path, map[string]string{"text": "Взял в работу"}), http.StatusCreated)
	expect(t, "владелец пишет", owner.do("POST", path, map[string]string{"text": "Отлично"}), http.StatusCreated)
	list := author.do("GET", path, nil)
	expect(t, "чтение", list, http.StatusOK)
	if len(list.list) != 2 {
		t.Fatalf("сообщений %d, ожидали 2", len(list.list))
	}

	stranger, _ := register(t)
	expect(t, "посторонний", stranger.do("GET", path, nil), http.StatusForbidden)

	expect(t, "удаление задачи", owner.do("DELETE", fmt.Sprintf("/company-tasks/%d", taskID), nil), http.StatusNoContent)
	expect(t, "чат после удаления", owner.do("GET", path, nil), http.StatusNotFound)
}

func TestCompanyAndTaskChatsAreSeparate(t *testing.T) {
	owner, companyID, _ := createCompany(t)
	defer owner.do("DELETE", "/me", nil)
	taskID := createTask(t, owner, owner, companyID)
	company := fmt.Sprintf("/companies/%d/messages", companyID)
	task := fmt.Sprintf("/company-tasks/%d/messages", taskID)

	first := owner.do("POST", company, map[string]string{"text": "Общее объявление"})
	expect(t, "сообщение компании", first, http.StatusCreated)
	expect(t, "обсуждение задачи", owner.do("POST", task, map[string]string{"text": "Проверить отчёт"}), http.StatusCreated)

	newer := owner.do("GET", fmt.Sprintf("%s?after_id=%d", company, int64(first.body["id"].(float64))), nil)
	expect(t, "обновление чата компании", newer, http.StatusOK)
	if len(newer.list) != 0 {
		t.Fatalf("в чате компании появились сообщения задачи: %v", newer.list)
	}

	chats := owner.do("GET", "/me/chats", nil)
	expect(t, "список переписок", chats, http.StatusOK)
	if len(chats.list) != 2 {
		t.Fatalf("ожидали две переписки: %v", chats.list)
	}
	previews := map[string]any{}
	for _, item := range chats.list {
		c := chat(item)
		previews[c["kind"].(string)] = c["last_text"]
	}
	for _, tc := range []struct{ kind, path, text string }{
		{"company", company, "Общее объявление"},
		{"company_task", task, "Проверить отчёт"},
	} {
		history := owner.do("GET", tc.path, nil)
		expect(t, "история", history, http.StatusOK)
		if previews[tc.kind] != tc.text || len(history.list) != 1 || chat(history.list[0])["text"] != tc.text {
			t.Fatalf("%s: последнее сообщение %v, история %v", tc.path, previews[tc.kind], history.list)
		}
	}
}

func TestDeleteOwnerRemovesCompany(t *testing.T) {
	owner, companyID, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	company := fmt.Sprintf("/companies/%d", companyID)
	expect(t, "компания до удаления владельца", user.do("GET", company, nil), http.StatusOK)

	expect(t, "удаление аккаунта", owner.do("DELETE", "/me", nil), http.StatusNoContent)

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

	personal := worker.do("POST", "/me/tasks", map[string]string{"title": "Своё"})

	expect(t, "удаление компании", owner.do("DELETE", fmt.Sprintf("/companies/%d", companyID), nil), http.StatusNoContent)

	interval, _ := time.ParseDuration(envValue("CLEANUP_INTERVAL"))
	deadline := time.Now().Add(2*interval + 5*time.Second)
	task := owner.do("GET", fmt.Sprintf("/company-tasks/%d", taskID), nil)
	for task.status != http.StatusNotFound && time.Now().Before(deadline) {
		time.Sleep(time.Second)
		task = owner.do("GET", fmt.Sprintf("/company-tasks/%d", taskID), nil)
	}
	expect(t, "задача после удаления", task, http.StatusNotFound)

	expect(t, "личная задача", worker.do("GET", fmt.Sprintf("/personal-tasks/%d", int64(personal.body["id"].(float64))), nil), http.StatusOK)
}
