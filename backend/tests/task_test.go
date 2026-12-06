package tests

import (
	"fmt"
	"net/http"
	"testing"
)

// taskSetup: компания с владельцем, админом и двумя участниками.
func taskSetup(t *testing.T) (owner, admin, author, worker *client, companyID int64) {
	t.Helper()
	owner, companyID, code := createCompany(t)

	admin, _ = register(t)
	author, _ = register(t)
	worker, _ = register(t)
	for _, c := range []*client{admin, author, worker} {
		expect(t, "вступление", c.do("POST", "/companies/join", map[string]string{"code": code}), http.StatusOK)
	}

	// делаем админа
	path := fmt.Sprintf("/companies/%d/members/%d", companyID, profileID(admin))
	expect(t, "назначить админа", owner.do("PUT", path, map[string]string{"role": "admin"}), http.StatusOK)
	return
}

// createTask: author ставит задачу на worker.
func createTask(t *testing.T, author, worker *client, companyID int64) int64 {
	t.Helper()
	res := author.do("POST", fmt.Sprintf("/companies/%d/tasks", companyID), map[string]any{
		"title": "Сделать отчёт", "responsible_id": profileID(worker),
	})
	expect(t, "создание задачи", res, http.StatusCreated)
	if res.body["status"] != "new" {
		t.Fatalf("статус новой задачи %v", res.body["status"])
	}
	return int64(res.body["id"].(float64))
}

func TestTaskCreateAndList(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	createTask(t, author, worker, companyID)

	// любой участник видит задачи компании
	list := owner.do("GET", fmt.Sprintf("/companies/%d/tasks", companyID), nil)
	expect(t, "список", list, http.StatusOK)
	if len(list.list) != 1 {
		t.Fatalf("задач %d, ожидали 1", len(list.list))
	}

	// посторонний — нет, и поставить задачу не может
	stranger, _ := register(t)
	expect(t, "посторонний смотрит", stranger.do("GET", fmt.Sprintf("/companies/%d/tasks", companyID), nil), http.StatusForbidden)
	res := stranger.do("POST", fmt.Sprintf("/companies/%d/tasks", companyID), map[string]any{"title": "x", "responsible_id": profileID(worker)})
	expect(t, "посторонний ставит", res, http.StatusForbidden)

	// ответственный должен быть из компании
	res = author.do("POST", fmt.Sprintf("/companies/%d/tasks", companyID), map[string]any{"title": "x", "responsible_id": profileID(stranger)})
	expect(t, "ответственный не из компании", res, http.StatusBadRequest)
}

func TestTaskUpdate(t *testing.T) {
	owner, _, author, worker, companyID := taskSetup(t)
	id := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d", id)

	// ответственный меняет статус, постановщик — название
	expect(t, "ответственный", worker.do("PUT", path, map[string]string{"status": "in_progress"}), http.StatusOK)
	res := author.do("PUT", path, map[string]string{"title": "Новый отчёт"})
	expect(t, "постановщик", res, http.StatusOK)
	if res.body["title"] != "Новый отчёт" || res.body["status"] != "in_progress" {
		t.Fatalf("задача после изменений %v", res.body)
	}

	// неверный статус
	expect(t, "неверный статус", worker.do("PUT", path, map[string]string{"status": "lost"}), http.StatusBadRequest)

	// владелец и админ могут менять любую задачу
	expect(t, "владелец меняет", owner.do("PUT", path, map[string]string{"status": "done"}), http.StatusOK)

	// обычный непричастный участник — нет
	other := joinedMember(t, owner, companyID)
	expect(t, "непричастный меняет", other.do("PUT", path, map[string]string{"status": "new"}), http.StatusForbidden)
}

// Регистрирует пользователя и добавляет его обычным участником компании.
func joinedMember(t *testing.T, owner *client, companyID int64) *client {
	t.Helper()
	c, _ := register(t)
	code := c.do("GET", "/me", nil).body["secret_code"]
	res := owner.do("POST", fmt.Sprintf("/companies/%d/members", companyID), map[string]any{"secret_code": code})
	expect(t, "добавить участника", res, http.StatusCreated)
	return c
}

func TestTaskChangeResponsible(t *testing.T) {
	owner, admin, author, worker, companyID := taskSetup(t)
	id := createTask(t, author, worker, companyID)
	path := fmt.Sprintf("/company-tasks/%d/responsible", id)

	// обычный непричастный участник не может
	other := joinedMember(t, owner, companyID)
	expect(t, "непричастный меняет", other.do("PUT", path, map[string]any{"responsible_id": profileID(other)}), http.StatusForbidden)

	// ответственный передаёт задачу админу
	res := worker.do("PUT", path, map[string]any{"responsible_id": profileID(admin)})
	expect(t, "ответственный передаёт", res, http.StatusOK)
	if res.body["responsible_id"] != float64(profileID(admin)) {
		t.Fatalf("ответственный %v", res.body["responsible_id"])
	}

	// прежний ответственный больше не причастен
	expect(t, "прежний ответственный", worker.do("PUT", fmt.Sprintf("/company-tasks/%d", id), map[string]string{"status": "done"}), http.StatusForbidden)

	// владелец может назначить ответственного, даже не будучи причастным
	expect(t, "владелец меняет", owner.do("PUT", path, map[string]any{"responsible_id": profileID(worker)}), http.StatusOK)
}

func TestPersonalTask(t *testing.T) {
	me, _ := register(t)

	// создаём личную задачу: ни компании, ни ответственного у неё нет
	res := me.do("POST", "/me/tasks", map[string]string{"title": "Купить хлеб"})
	expect(t, "создание", res, http.StatusCreated)
	if res.body["status"] != "new" {
		t.Fatalf("статус %v", res.body["status"])
	}
	if _, ok := res.body["company_id"]; ok {
		t.Fatal("у личной задачи есть компания")
	}
	path := fmt.Sprintf("/personal-tasks/%d", int64(res.body["id"].(float64)))

	// она в списке личных
	list := me.do("GET", "/me/tasks", nil)
	expect(t, "список", list, http.StatusOK)
	if len(list.list) != 1 {
		t.Fatalf("личных задач %d, ожидали 1", len(list.list))
	}

	// автор меняет статус
	expect(t, "статус", me.do("PUT", path, map[string]string{"status": "done"}), http.StatusOK)

	// чужой не видит, не меняет и не удаляет — как будто задачи нет
	other, _ := register(t)
	expect(t, "чужой смотрит", other.do("GET", path, nil), http.StatusNotFound)
	expect(t, "чужой меняет", other.do("PUT", path, map[string]string{"status": "new"}), http.StatusNotFound)
	expect(t, "чужой удаляет", other.do("DELETE", path, nil), http.StatusNotFound)
	if len(other.do("GET", "/me/tasks", nil).list) != 0 {
		t.Fatal("чужой видит личную задачу в своём списке")
	}

	// автор удаляет
	expect(t, "удаление", me.do("DELETE", path, nil), http.StatusNoContent)
	expect(t, "после удаления", me.do("GET", path, nil), http.StatusNotFound)
}

func TestTaskDelete(t *testing.T) {
	owner, admin, author, worker, companyID := taskSetup(t)

	// постановщик и ответственный удалить не могут
	id := createTask(t, author, worker, companyID)
	expect(t, "постановщик удаляет", author.do("DELETE", fmt.Sprintf("/company-tasks/%d", id), nil), http.StatusForbidden)
	expect(t, "ответственный удаляет", worker.do("DELETE", fmt.Sprintf("/company-tasks/%d", id), nil), http.StatusForbidden)

	// админ и владелец — могут
	expect(t, "админ удаляет", admin.do("DELETE", fmt.Sprintf("/company-tasks/%d", id), nil), http.StatusNoContent)
	expect(t, "после удаления", owner.do("GET", fmt.Sprintf("/company-tasks/%d", id), nil), http.StatusNotFound)

	id = createTask(t, author, worker, companyID)
	expect(t, "владелец удаляет", owner.do("DELETE", fmt.Sprintf("/company-tasks/%d", id), nil), http.StatusNoContent)
}
