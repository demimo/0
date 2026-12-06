// Package platform — общее для всех модулей: ответы и ошибки, текущий пользователь,
// параметры запросов, CORS, лимиты и лог запросов. От модулей не зависит.
package platform

import (
	"context"
	"net/http"
)

// current — кто отправил запрос: аккаунт, профиль и сессия.
type current struct {
	accountID int64
	profileID int64
	sessionID int64
}

// ключ, под которым текущий пользователь лежит в контексте запроса
type currentKey struct{}

// Запоминает в запросе, кто его отправил. Вызывает проверка входа модуля user;
// дальше обработчики узнают пользователя через CurrentAccountID и подобные.
// Запрос нельзя менять на месте, поэтому возвращается копия с новым контекстом.
func WithCurrent(r *http.Request, accountID, profileID, sessionID int64) *http.Request {
	ctx := context.WithValue(r.Context(), currentKey{}, current{accountID, profileID, sessionID})
	return r.WithContext(ctx)
}

// Возвращает id аккаунта текущего пользователя.
// Работает только в обработчиках за проверкой входа.
func CurrentAccountID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).accountID
}

// Возвращает id профиля текущего пользователя.
// Работает только в обработчиках за проверкой входа.
func CurrentProfileID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).profileID
}

// Возвращает id текущей сессии.
// Работает только в обработчиках за проверкой входа.
func CurrentSessionID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).sessionID
}
