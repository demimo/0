package tests

import (
	"bytes"
	"net/http"
	"strconv"
	"testing"
)

func TestStorageQuota(t *testing.T) {
	expect(t, "место без входа", newClient(t).do("GET", "/me/storage", nil), http.StatusUnauthorized)

	me, _ := register(t)
	quotaMB, _ := strconv.Atoi(envValue("STORAGE_QUOTA_MB"))

	// пока ничего не загружено
	res := me.do("GET", "/me/storage", nil)
	expect(t, "место", res, http.StatusOK)
	if res.body["used"] != float64(0) || res.body["quota"] != float64(quotaMB<<20) {
		t.Fatalf("место до загрузки: %v", res.body)
	}

	// аватар на чуть больше половины места — влезает и считается
	half := bytes.Repeat([]byte("a"), quotaMB<<20/2+1)
	expect(t, "аватар", me.upload("PUT", "/me/avatar", "", "я.png", "image/png", half), http.StatusOK)
	res = me.do("GET", "/me/storage", nil)
	if res.body["used"] != float64(len(half)) {
		t.Fatalf("место после аватара: %v", res.body)
	}

	// ещё столько же в личную задачу — уже не влезает
	task := me.do("POST", "/me/tasks", map[string]string{"title": "Файлы"})
	path := "/personal-tasks/" + strconv.Itoa(int(task.body["id"].(float64))) + "/messages"
	expect(t, "сверх места", me.upload("POST", path, "", "b.bin", "application/octet-stream", half), http.StatusRequestEntityTooLarge)

	// маленький файл ещё влезает
	expect(t, "маленький файл", me.upload("POST", path, "", "c.txt", "text/plain", []byte("c")), http.StatusCreated)
}

func TestConcurrentStorageQuota(t *testing.T) {
	me, _ := register(t)
	task := me.do("POST", "/me/tasks", map[string]string{"title": "Одновременные загрузки"})
	expect(t, "личная задача", task, http.StatusCreated)
	path := "/personal-tasks/" + strconv.Itoa(int(task.body["id"].(float64))) + "/messages"
	quotaMB, _ := strconv.Atoi(envValue("STORAGE_QUOTA_MB"))
	half := bytes.Repeat([]byte("a"), (quotaMB<<20)/2+1)

	// У аватара и вложения одна квота, места хватает только на один из файлов.
	var avatar, message int
	t.Run("загрузки", func(t *testing.T) {
		t.Run("аватар", func(t *testing.T) {
			t.Parallel()
			c := &client{t: t, session: me.session}
			avatar = c.upload("PUT", "/me/avatar", "", "a.png", "image/png", half).status
		})
		t.Run("вложение", func(t *testing.T) {
			t.Parallel()
			c := &client{t: t, session: me.session}
			message = c.sendFile(path, "", "b.txt", "text/plain", half).status
		})
	})
	if !(avatar == http.StatusOK && message == http.StatusRequestEntityTooLarge ||
		avatar == http.StatusRequestEntityTooLarge && message == http.StatusCreated) {
		t.Fatalf("ожидали одну успешную загрузку и один отказ, аватар %d, вложение %d", avatar, message)
	}
	usage := me.do("GET", "/me/storage", nil)
	expect(t, "занятое место", usage, http.StatusOK)
	if usage.body["used"] != float64(len(half)) {
		t.Fatalf("занято больше одного файла: %v", usage.body)
	}
}
