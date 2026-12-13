package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestTasksPage(t *testing.T) {
	me, _ := register(t)

	// ставим 5 личных задач
	for i := 1; i <= 5; i++ {
		me.do("POST", "/me/tasks", map[string]string{"title": fmt.Sprintf("Задача %d", i)})
	}

	// первая порция — 2 самые новые
	first := me.do("GET", "/me/tasks?limit=2", nil)
	expect(t, "первая порция", first, http.StatusOK)
	if len(first.list) != 2 || title(first.list[0]) != "Задача 5" || title(first.list[1]) != "Задача 4" {
		t.Fatalf("первая порция: %v", first.list)
	}

	// следующая — старше последней полученной
	lastID := int64(first.list[1].(map[string]any)["id"].(float64))
	next := me.do("GET", fmt.Sprintf("/me/tasks?limit=2&before_id=%d", lastID), nil)
	if len(next.list) != 2 || title(next.list[0]) != "Задача 3" || title(next.list[1]) != "Задача 2" {
		t.Fatalf("следующая порция: %v", next.list)
	}

	// неверный limit — 400
	expect(t, "limit=0", me.do("GET", "/me/tasks?limit=0", nil), http.StatusBadRequest)
}

func TestMessagesPage(t *testing.T) {
	owner, companyID, _ := createCompany(t)
	path := fmt.Sprintf("/companies/%d/messages", companyID)

	// пишем 5 сообщений
	for i := 1; i <= 5; i++ {
		owner.do("POST", path, map[string]string{"text": fmt.Sprintf("%d", i)})
	}

	// первая порция — 2 последних, по порядку отправки
	last := owner.do("GET", path+"?limit=2", nil)
	expect(t, "последние", last, http.StatusOK)
	if len(last.list) != 2 || text(last.list[0]) != "4" || text(last.list[1]) != "5" {
		t.Fatalf("последние: %v", last.list)
	}

	// более старые — до первого полученного
	firstID := int64(last.list[0].(map[string]any)["id"].(float64))
	older := owner.do("GET", fmt.Sprintf("%s?limit=2&before_id=%d", path, firstID), nil)
	if len(older.list) != 2 || text(older.list[0]) != "2" || text(older.list[1]) != "3" {
		t.Fatalf("более старые: %v", older.list)
	}

	// новые после последнего полученного — пока нет
	lastID := int64(last.list[1].(map[string]any)["id"].(float64))
	newer := owner.do("GET", fmt.Sprintf("%s?after_id=%d", path, lastID), nil)
	if len(newer.list) != 0 {
		t.Fatalf("новые: %v", newer.list)
	}
}

func TestMessagesSearch(t *testing.T) {
	owner, companyID, _ := createCompany(t)
	path := fmt.Sprintf("/companies/%d/messages", companyID)

	// пишем сообщения; «отчёт» — во втором и четвёртом, «100%» — в пятом
	texts := []string{"привет", "готов ОТЧЁТ за май", "созвон завтра", "отчёт поправил", "скидка 100%"}
	for _, text := range texts {
		owner.do("POST", path, map[string]string{"text": text})
	}

	// ищем без учёта регистра, по части слова; найденное — по порядку отправки
	found := owner.do("GET", path+"?q=отч", nil)
	expect(t, "поиск", found, http.StatusOK)
	if len(found.list) != 2 || text(found.list[0]) != "готов ОТЧЁТ за май" || text(found.list[1]) != "отчёт поправил" {
		t.Fatalf("поиск «отч»: %v", found.list)
	}

	// % в запросе — обычный символ, а не «что угодно»
	percent := owner.do("GET", path+"?q=%25", nil)
	if len(percent.list) != 1 || text(percent.list[0]) != "скидка 100%" {
		t.Fatalf("поиск «%%»: %v", percent.list)
	}

	// найденное в окружении — два обычных запроса: до него (вместе с ним) и после
	foundID := int64(found.list[0].(map[string]any)["id"].(float64))
	before := owner.do("GET", fmt.Sprintf("%s?before_id=%d", path, foundID+1), nil)
	after := owner.do("GET", fmt.Sprintf("%s?after_id=%d", path, foundID), nil)
	if len(before.list) != 2 || text(before.list[0]) != "привет" || text(before.list[1]) != "готов ОТЧЁТ за май" {
		t.Fatalf("до найденного: %v", before.list)
	}
	if len(after.list) != 3 || text(after.list[0]) != "созвон завтра" {
		t.Fatalf("после найденного: %v", after.list)
	}

	// посторонний не ищет в чужой компании
	stranger, _ := register(t)
	expect(t, "посторонний ищет", stranger.do("GET", path+"?q=отч", nil), http.StatusForbidden)
}

// Название задачи из элемента списка.
func title(item any) string {
	return item.(map[string]any)["title"].(string)
}

// Текст сообщения из элемента списка.
func text(item any) string {
	return item.(map[string]any)["text"].(string)
}
