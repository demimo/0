package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestChats(t *testing.T) {
	_, _, author, worker, companyID := taskSetup(t)

	chats := worker.do("GET", "/me/chats", nil)
	expect(t, "список переписок", chats, http.StatusOK)
	if len(chats.list) != 1 || chat(chats.list[0])["kind"] != "company" || chat(chats.list[0])["last_text"] != nil {
		t.Fatalf("только пустой чат компании: %v", chats.list)
	}

	taskID := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d/messages", taskID)
	expect(t, "сообщение по задаче компании", author.do("POST", path, map[string]string{"text": "по задаче"}), http.StatusCreated)

	personal := worker.do("POST", "/me/tasks", map[string]string{"title": "Своё"})
	expect(t, "личная задача", personal, http.StatusCreated)
	personalPath := fmt.Sprintf("/personal-tasks/%d/messages", int64(personal.body["id"].(float64)))
	expect(t, "отправка в личную задачу", worker.do("POST", personalPath, map[string]string{"text": "заметка"}), http.StatusNotFound)
	expect(t, "чтение личной задачи", worker.do("GET", personalPath, nil), http.StatusNotFound)
	expect(t, "вложение личной задачи", worker.do("GET", personalPath+"/1/file", nil), http.StatusNotFound)

	chats = worker.do("GET", "/me/chats", nil)
	expect(t, "список переписок", chats, http.StatusOK)
	if len(chats.list) != 2 {
		t.Fatalf("ожидали 2 переписки: %v", chats.list)
	}
	if chat(chats.list[0])["kind"] != "company_task" || chat(chats.list[0])["last_text"] != "по задаче" {
		t.Fatalf("первой должна быть задача компании: %v", chats.list[0])
	}
	if chat(chats.list[1])["kind"] != "company" {
		t.Fatalf("последним должен быть пустой чат компании: %v", chats.list[1])
	}
}

func chat(item any) map[string]any {
	return item.(map[string]any)
}

func TestChatListMembership(t *testing.T) {
	_, member, author, worker, companyID := taskSetup(t)
	id := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d/messages", id)
	check := func(want int, last string) {
		t.Helper()
		chats := member.do("GET", "/me/chats", nil)
		expect(t, "список чатов", chats, http.StatusOK)
		if len(chats.list) != want || (last != "" && chat(chats.list[0])["last_text"] != last) {
			t.Fatalf("ожидали %d чатов и последнее сообщение %q, получили %v", want, last, chats.list)
		}
	}
	expect(t, "сообщение автора", author.do("POST", path, map[string]string{"text": "начало"}), 201)
	check(1, "")
	expect(t, "участие в обсуждении", member.do("POST", path, map[string]string{"text": "ответ"}), 201)
	expect(t, "продолжение обсуждения", author.do("POST", path, map[string]string{"text": "итог"}), 201)
	check(2, "итог")
	expect(t, "выход", member.do("POST", fmt.Sprintf("/companies/%d/leave", companyID), nil), 204)
	check(0, "")
}
