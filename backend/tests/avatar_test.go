package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestListProfiles(t *testing.T) {
	anna, _ := register(t)
	boris, _ := register(t)

	path := fmt.Sprintf("/profiles?ids=%d,%d,999999999", profileID(anna), profileID(boris))
	res := newClient(t).do("GET", path, nil)
	expect(t, "профили пачкой", res, http.StatusOK)
	if len(res.list) != 2 {
		t.Fatalf("ожидали 2 профиля: %v", res.list)
	}

	expect(t, "неверные ids", newClient(t).do("GET", "/profiles?ids=1,abc", nil), http.StatusBadRequest)
}

func TestAvatar(t *testing.T) {
	me, _ := register(t)
	id := profileID(me)
	avatar := fmt.Sprintf("/profiles/%d/avatar", id)

	status, _, _ := newClient(t).download(avatar)
	if status != http.StatusNotFound {
		t.Fatalf("аватар до загрузки: код %d", status)
	}

	expect(t, "не картинка", me.upload("PUT", "/me/avatar", "", "a.txt", "text/plain", []byte("a")), http.StatusBadRequest)

	picture := []byte("\x89PNG аватар")
	res := me.upload("PUT", "/me/avatar", "", "я.png", "image/png", picture)
	expect(t, "поставить аватар", res, http.StatusOK)
	if res.body["avatar_id"] == nil {
		t.Fatal("нет avatar_id после загрузки")
	}

	status, contentType, content := newClient(t).download(avatar)
	if status != http.StatusOK || contentType != "image/png" || string(content) != string(picture) {
		t.Fatalf("аватар: код %d, тип %q, содержимое %q", status, contentType, content)
	}

	res = me.do("DELETE", "/me/avatar", nil)
	expect(t, "убрать аватар", res, http.StatusOK)
	if res.body["avatar_id"] != nil {
		t.Fatal("avatar_id остался после удаления")
	}
	if used := me.do("GET", "/me/storage", nil).body["used"]; used != float64(0) {
		t.Fatalf("место после удаления аватара: %v", used)
	}
	status, _, _ = newClient(t).download(avatar)
	if status != http.StatusNotFound {
		t.Fatalf("аватар после удаления: код %d", status)
	}
}
