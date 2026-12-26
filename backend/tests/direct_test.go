package tests

import (
	"fmt"
	"net/http"
	"testing"
)

func TestDirectMessages(t *testing.T) {
	anna, _ := register(t)
	boris, _ := register(t)
	borisID := profileID(boris)
	annaID := profileID(anna)

	// Анна находит Бориса по его секретному коду
	code := boris.do("GET", "/me", nil).body["secret_code"].(string)
	found := anna.do("GET", "/profiles/by-code?code="+code, nil)
	expect(t, "поиск по коду", found, http.StatusOK)
	if int64(found.body["id"].(float64)) != borisID {
		t.Fatalf("нашёлся не тот профиль: %v", found.body)
	}
	expect(t, "неверный код", anna.do("GET", "/profiles/by-code?code=nope", nil), http.StatusNotFound)

	// Анна пишет Борису, Борис отвечает
	expect(t, "Анна пишет", anna.do("POST", fmt.Sprintf("/profiles/%d/messages", borisID), map[string]string{"text": "Привет!"}), http.StatusCreated)
	expect(t, "Борис отвечает", boris.do("POST", fmt.Sprintf("/profiles/%d/messages", annaID), map[string]string{"text": "Привет, Анна"}), http.StatusCreated)

	// оба видят одну и ту же переписку
	fromAnna := anna.do("GET", fmt.Sprintf("/profiles/%d/messages", borisID), nil)
	fromBoris := boris.do("GET", fmt.Sprintf("/profiles/%d/messages", annaID), nil)
	if len(fromAnna.list) != 2 || len(fromBoris.list) != 2 || text(fromAnna.list[1]) != "Привет, Анна" {
		t.Fatalf("переписка: у Анны %v, у Бориса %v", fromAnna.list, fromBoris.list)
	}

	// посторонний видит только свою (пустую) переписку с Анной
	stranger, _ := register(t)
	if len(stranger.do("GET", fmt.Sprintf("/profiles/%d/messages", annaID), nil).list) != 0 {
		t.Fatal("посторонний видит чужую переписку")
	}

	// у Бориса в списке переписок — переписка с Анной
	chats := boris.do("GET", "/me/chats", nil)
	if len(chats.list) != 1 || chat(chats.list[0])["kind"] != "direct" || int64(chat(chats.list[0])["id"].(float64)) != annaID {
		t.Fatalf("список переписок Бориса: %v", chats.list)
	}

	// себе писать нельзя, несуществующему — тоже
	expect(t, "себе", anna.do("POST", fmt.Sprintf("/profiles/%d/messages", annaID), map[string]string{"text": "я"}), http.StatusBadRequest)
	expect(t, "несуществующему", anna.do("POST", "/profiles/999999999/messages", map[string]string{"text": "кто тут"}), http.StatusNotFound)
}

func TestDirectMessageFileAccess(t *testing.T) {
	sender, _ := register(t)
	recipient, _ := register(t)
	stranger, _ := register(t)
	path := fmt.Sprintf("/profiles/%d/messages", profileID(recipient))
	sent := sender.sendFile(path, "", "личное.txt", "text/plain", []byte("личное"))
	expect(t, "личное вложение", sent, http.StatusCreated)

	url := fmt.Sprintf("/profiles/%d/messages/%d/file", profileID(sender), int64(sent.body["id"].(float64)))
	status, contentType, data := recipient.download(url)
	if status != http.StatusOK || contentType != "text/plain" || string(data) != "личное" {
		t.Fatalf("скачивание получателем: %d %s %q", status, contentType, data)
	}
	if status, _, _ := stranger.download(url); status != http.StatusNotFound {
		t.Fatalf("чужая переписка: код %d, ожидали 404", status)
	}
}
