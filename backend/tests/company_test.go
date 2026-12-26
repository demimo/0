package tests

import (
	"fmt"
	"net/http"
	"testing"
)

// Регистрирует владельца и создаёт ему компанию.
func createCompany(t *testing.T) (*client, int64, string) {
	t.Helper()
	owner, _ := register(t)
	res := owner.do("POST", "/companies", map[string]string{"name": "Рога и копыта"})
	expect(t, "создание компании", res, http.StatusCreated)
	return owner, int64(res.body["id"].(float64)), res.body["join_code"].(string)
}

// Возвращает id профиля клиента — по нему участника указывают в путях.
func profileID(c *client) int64 {
	return int64(c.do("GET", "/me/profile", nil).body["id"].(float64))
}

func TestCompanyCreate(t *testing.T) {
	// без входа — 401
	expect(t, "без входа", newClient(t).do("GET", "/companies", nil), http.StatusUnauthorized)

	owner, id, _ := createCompany(t)

	// компания есть в списке моих
	mine := owner.do("GET", "/companies", nil)
	expect(t, "мои компании", mine, http.StatusOK)
	if len(mine.list) != 1 {
		t.Fatalf("компаний %d, ожидали 1", len(mine.list))
	}

	// создатель — владелец
	members := owner.do("GET", fmt.Sprintf("/companies/%d/members", id), nil)
	if members.list[0].(map[string]any)["role"] != "owner" {
		t.Fatalf("роль создателя %v", members.list[0])
	}

	// посторонний компанию не видит
	stranger, _ := register(t)
	expect(t, "посторонний", stranger.do("GET", fmt.Sprintf("/companies/%d", id), nil), http.StatusForbidden)
}

func TestCompanyJoinLeave(t *testing.T) {
	_, id, code := createCompany(t)
	user, _ := register(t)

	// неверный код
	expect(t, "неверный код", user.do("POST", "/companies/join", map[string]string{"code": "nope"}), http.StatusNotFound)

	// вступаем по коду — участник видит компанию
	expect(t, "вступление", user.do("POST", "/companies/join", map[string]string{"code": code}), http.StatusOK)
	seen := user.do("GET", fmt.Sprintf("/companies/%d", id), nil)
	expect(t, "видит компанию", seen, http.StatusOK)

	// обычный участник код компании не видит — ни в компании, ни в списке своих
	if _, ok := seen.body["join_code"]; ok {
		t.Fatal("участник видит код компании")
	}
	mine := user.do("GET", "/companies", nil)
	if _, ok := mine.list[0].(map[string]any)["join_code"]; ok {
		t.Fatal("участник видит код компании в списке")
	}

	// второй раз нельзя
	expect(t, "повторно", user.do("POST", "/companies/join", map[string]string{"code": code}), http.StatusConflict)

	// выходим — больше не видит
	expect(t, "выход", user.do("POST", fmt.Sprintf("/companies/%d/leave", id), nil), http.StatusNoContent)
	expect(t, "после выхода", user.do("GET", fmt.Sprintf("/companies/%d", id), nil), http.StatusForbidden)
}

func TestCompanyRegenerateJoinCode(t *testing.T) {
	owner, id, oldCode := createCompany(t)
	path := fmt.Sprintf("/companies/%d/join-code", id)

	// обычный участник код не меняет
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": oldCode})
	expect(t, "участник меняет код", user.do("POST", path, nil), http.StatusForbidden)

	// владелец меняет код — он другой
	res := owner.do("POST", path, nil)
	expect(t, "владелец меняет код", res, http.StatusOK)
	newCode := res.body["join_code"].(string)
	if newCode == oldCode {
		t.Fatal("код не изменился")
	}

	// по старому коду вступить нельзя, по новому — можно
	newcomer, _ := register(t)
	expect(t, "старый код", newcomer.do("POST", "/companies/join", map[string]string{"code": oldCode}), http.StatusNotFound)
	expect(t, "новый код", newcomer.do("POST", "/companies/join", map[string]string{"code": newCode}), http.StatusOK)
}

func TestCompanyOwnerOnly(t *testing.T) {
	owner, id, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	path := fmt.Sprintf("/companies/%d", id)

	// участник не может переименовать и удалить
	expect(t, "участник переименовывает", user.do("PUT", path, map[string]string{"name": "x"}), http.StatusForbidden)
	expect(t, "участник удаляет", user.do("DELETE", path, nil), http.StatusForbidden)

	// владелец может переименовать
	res := owner.do("PUT", path, map[string]string{"name": "Новое имя"})
	expect(t, "владелец переименовывает", res, http.StatusOK)
	if res.body["name"] != "Новое имя" {
		t.Fatalf("название %v", res.body["name"])
	}

	// владелец удаляет — компании больше нет
	expect(t, "владелец удаляет", owner.do("DELETE", path, nil), http.StatusNoContent)
	expect(t, "после удаления", owner.do("GET", path, nil), http.StatusForbidden)
}

func TestCompanyAddRemoveMembers(t *testing.T) {
	owner, id, code := createCompany(t)
	members := fmt.Sprintf("/companies/%d/members", id)

	// обычный участник не может добавлять
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	newcomer, _ := register(t)
	newcomerCode := newcomer.do("GET", "/me", nil).body["secret_code"]
	expect(t, "участник добавляет", user.do("POST", members, map[string]any{"secret_code": newcomerCode}), http.StatusForbidden)

	// владелец делает участника админом
	userMember := profileID(user)
	expect(t, "назначить админа", owner.do("PUT", fmt.Sprintf("%s/%d", members, userMember), map[string]string{"role": "admin"}), http.StatusOK)

	// админ добавляет по секретному коду
	added := user.do("POST", members, map[string]any{"secret_code": newcomerCode})
	expect(t, "админ добавляет", added, http.StatusCreated)
	if added.body["role"] != "member" {
		t.Fatalf("роль добавленного %v", added.body["role"])
	}
	expect(t, "новичок видит компанию", newcomer.do("GET", fmt.Sprintf("/companies/%d", id), nil), http.StatusOK)

	// неверный секретный код
	expect(t, "неверный код", user.do("POST", members, map[string]any{"secret_code": "nope"}), http.StatusNotFound)

	// админ удаляет участника
	newcomerMember := profileID(newcomer)
	expect(t, "админ удаляет", user.do("DELETE", fmt.Sprintf("%s/%d", members, newcomerMember), nil), http.StatusNoContent)
	expect(t, "удалённый не видит", newcomer.do("GET", fmt.Sprintf("/companies/%d", id), nil), http.StatusForbidden)

	// владельца удалить нельзя
	ownerMember := profileID(owner)
	expect(t, "удалить владельца", user.do("DELETE", fmt.Sprintf("%s/%d", members, ownerMember), nil), http.StatusConflict)

	// менять роли может только владелец
	expect(t, "админ меняет роль", user.do("PUT", fmt.Sprintf("%s/%d", members, userMember), map[string]string{"role": "member"}), http.StatusForbidden)
	expect(t, "неверная роль", owner.do("PUT", fmt.Sprintf("%s/%d", members, userMember), map[string]string{"role": "boss"}), http.StatusBadRequest)
}

func TestCompanyTransferOwnership(t *testing.T) {
	owner, id, code := createCompany(t)
	user, _ := register(t)
	user.do("POST", "/companies/join", map[string]string{"code": code})
	leave := fmt.Sprintf("/companies/%d/leave", id)

	// владелец не может выйти, пока владеет
	expect(t, "владелец выходит", owner.do("POST", leave, nil), http.StatusConflict)

	// Отсутствующий получатель — откатить смену роли владельца.
	missing := fmt.Sprintf("/companies/%d/members/0/transfer-ownership", id)
	expect(t, "нет участника", owner.do("POST", missing, nil), http.StatusNotFound)
	expect(t, "владелец сохранил роль", owner.do("POST", leave, nil), http.StatusConflict)

	// передаём владение участнику
	userMember := profileID(user)
	// через смену роли владельцем не сделать — только отдельной кнопкой
	expect(t, "роль owner", owner.do("PUT", fmt.Sprintf("/companies/%d/members/%d", id, userMember), map[string]string{"role": "owner"}), http.StatusBadRequest)

	// передать владение может только владелец
	expect(t, "участник передаёт", user.do("POST", fmt.Sprintf("/companies/%d/members/%d/transfer-ownership", id, userMember), nil), http.StatusForbidden)

	res := owner.do("POST", fmt.Sprintf("/companies/%d/members/%d/transfer-ownership", id, userMember), nil)
	expect(t, "передача владения", res, http.StatusOK)

	// прежний владелец стал админом, новый — владельцем
	list := owner.do("GET", fmt.Sprintf("/companies/%d/members", id), nil)
	owners := 0
	for _, item := range list.list {
		m := item.(map[string]any)
		if m["role"] == "owner" {
			owners++
			if m["profile_id"] != float64(profileID(user)) {
				t.Fatalf("владелец не тот: %v", m)
			}
		}
		if m["profile_id"] == float64(profileID(owner)) && m["role"] != "admin" {
			t.Fatalf("прежний владелец не админ: %v", m)
		}
	}
	if owners != 1 {
		t.Fatalf("владельцев %d, ожидали 1", owners)
	}

	// теперь прежний владелец может выйти
	expect(t, "выход после передачи", owner.do("POST", leave, nil), http.StatusNoContent)
}

func TestConcurrentOwnershipTransfer(t *testing.T) {
	owner, _, author, worker, id := taskSetup(t)
	members := fmt.Sprintf("/companies/%d/members", id)
	targets := []int64{profileID(author), profileID(worker)}
	statuses := make([]int, len(targets))
	t.Run("две передачи от одного владельца", func(t *testing.T) {
		for i, target := range targets {
			t.Run(fmt.Sprint(target), func(t *testing.T) {
				t.Parallel()
				c := &client{t: t, session: owner.session}
				path := fmt.Sprintf("%s/%d/transfer-ownership", members, target)
				statuses[i] = c.do("POST", path, nil).status
			})
		}
	})

	if !(statuses[0] == 200 && statuses[1] == 403 || statuses[0] == 403 && statuses[1] == 200) {
		t.Fatalf("ожидали одну успешную передачу и один отказ, получили %v", statuses)
	}
	list := owner.do("GET", members, nil)
	expect(t, "участники после передачи", list, http.StatusOK)
	owners := 0
	for _, item := range list.list {
		if item.(map[string]any)["role"] == "owner" {
			owners++
		}
	}
	if owners != 1 {
		t.Fatalf("владельцев %d, ожидали 1", owners)
	}
}
