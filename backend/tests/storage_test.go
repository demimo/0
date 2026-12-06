package tests

import (
	"bytes"
	"net/http"
	"strconv"
	"testing"
)

func TestStorageQuota(t *testing.T) {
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
