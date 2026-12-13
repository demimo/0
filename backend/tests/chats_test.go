package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestChats(t *testing.T) {
	_, _, author, worker, companyID := taskSetup(t)

	// пустой общий чат компании виден сразу
	chats := worker.do("GET", "/me/chats", nil)
	expect(t, "список переписок", chats, http.StatusOK)
	if len(chats.list) != 1 || chat(chats.list[0])["kind"] != "company" || chat(chats.list[0])["last_text"] != nil {
		t.Fatalf("только пустой чат компании: %v", chats.list)
	}

	// задача, где worker — ответственный: пишет постановщик, worker сам не писал
	taskID := createTask(t, author, worker, companyID)
	author.do("POST", fmt.Sprintf("/company-tasks/%d/messages", taskID), map[string]string{"text": "по задаче"})

	// личная задача с перепиской
	personal := worker.do("POST", "/me/tasks", map[string]string{"title": "Своё"})
	worker.do("POST", fmt.Sprintf("/personal-tasks/%d/messages", int64(personal.body["id"].(float64))), map[string]string{"text": "заметка"})

	// три переписки; свежая — первой, пустой чат компании — последним
	chats = worker.do("GET", "/me/chats", nil)
	if len(chats.list) != 3 {
		t.Fatalf("ожидали 3 переписки: %v", chats.list)
	}
	if chat(chats.list[0])["kind"] != "personal_task" || chat(chats.list[0])["last_text"] != "заметка" {
		t.Fatalf("первой должна быть личная задача: %v", chats.list[0])
	}
	if chat(chats.list[1])["kind"] != "company_task" || chat(chats.list[1])["last_text"] != "по задаче" {
		t.Fatalf("второй должна быть задача компании: %v", chats.list[1])
	}
	if chat(chats.list[2])["kind"] != "company" {
		t.Fatalf("последним должен быть пустой чат компании: %v", chats.list[2])
	}
}

// Переписка из элемента списка.
func chat(item any) map[string]any {
	return item.(map[string]any)
}
