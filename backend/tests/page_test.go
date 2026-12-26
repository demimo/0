package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestTasksPage(t *testing.T) {
	me, _ := register(t)

	for i := 1; i <= 5; i++ {
		me.do("POST", "/me/tasks", map[string]string{"title": fmt.Sprintf("Задача %d", i)})
	}

	first := me.do("GET", "/me/tasks?limit=2", nil)
	expect(t, "первая порция", first, http.StatusOK)
	if len(first.list) != 2 || title(first.list[0]) != "Задача 5" || title(first.list[1]) != "Задача 4" {
		t.Fatalf("первая порция: %v", first.list)
	}

	lastID := int64(first.list[1].(map[string]any)["id"].(float64))
	next := me.do("GET", fmt.Sprintf("/me/tasks?limit=2&before_id=%d", lastID), nil)
	if len(next.list) != 2 || title(next.list[0]) != "Задача 3" || title(next.list[1]) != "Задача 2" {
		t.Fatalf("следующая порция: %v", next.list)
	}

	expect(t, "limit=0", me.do("GET", "/me/tasks?limit=0", nil), http.StatusBadRequest)
}

func TestMessagesPage(t *testing.T) {
	owner, companyID, _ := createCompany(t)
	path := fmt.Sprintf("/companies/%d/messages", companyID)

	for i := 1; i <= 5; i++ {
		owner.do("POST", path, map[string]string{"text": fmt.Sprintf("%d", i)})
	}

	last := owner.do("GET", path+"?limit=2", nil)
	expect(t, "последние", last, http.StatusOK)
	if len(last.list) != 2 || text(last.list[0]) != "4" || text(last.list[1]) != "5" {
		t.Fatalf("последние: %v", last.list)
	}

	firstID := int64(last.list[0].(map[string]any)["id"].(float64))
	older := owner.do("GET", fmt.Sprintf("%s?limit=2&before_id=%d", path, firstID), nil)
	if len(older.list) != 2 || text(older.list[0]) != "2" || text(older.list[1]) != "3" {
		t.Fatalf("более старые: %v", older.list)
	}

	lastID := int64(last.list[1].(map[string]any)["id"].(float64))
	newer := owner.do("GET", fmt.Sprintf("%s?after_id=%d", path, lastID), nil)
	if len(newer.list) != 0 {
		t.Fatalf("новые: %v", newer.list)
	}
}

func title(item any) string {
	return item.(map[string]any)["title"].(string)
}

func text(item any) string {
	return item.(map[string]any)["text"].(string)
}
