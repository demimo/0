package platform

import (
	"context"
	"net/http"
)

type current struct {
	accountID int64
	profileID int64
	sessionID int64
}

type currentKey struct{}

func WithCurrent(r *http.Request, accountID, profileID, sessionID int64) *http.Request {
	ctx := context.WithValue(r.Context(), currentKey{}, current{accountID, profileID, sessionID})
	return r.WithContext(ctx)
}

func CurrentAccountID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).accountID
}

func CurrentProfileID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).profileID
}

func CurrentSessionID(r *http.Request) int64 {
	return r.Context().Value(currentKey{}).(current).sessionID
}
