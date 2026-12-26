package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	const origin = "https://app.example"
	handler := CORS(origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			t.Fatal("предварительный запрос дошёл до обработчика")
		}
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		method, from, requested, header string
		allowed                         bool
	}{
		{"GET", origin, "", "", true},
		{"GET", "https://other.example", "", "", false},
		{"OPTIONS", origin, "PUT", "content-type", true},
		{"OPTIONS", origin, "DELETE", "", true},
		{"OPTIONS", origin, "POST", "x-custom", false},
		{"OPTIONS", origin, "PATCH", "", false},
		{"OPTIONS", "https://other.example", "GET", "", false},
	} {
		req := httptest.NewRequest(tc.method, "/me", nil)
		req.Header.Set("Origin", tc.from)
		if tc.requested != "" {
			req.Header.Set("Access-Control-Request-Method", tc.requested)
		}
		if tc.header != "" {
			req.Header.Set("Access-Control-Request-Headers", tc.header)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if tc.method == "OPTIONS" && w.Code != http.StatusNoContent {
			t.Errorf("%+v: код %d", tc, w.Code)
		}
		got := w.Header().Get("Access-Control-Allow-Origin")
		credentials := w.Header().Get("Access-Control-Allow-Credentials")
		if tc.allowed && (got != origin || credentials != "true") ||
			!tc.allowed && (got != "" || credentials != "") {
			t.Errorf("%+v: заголовки %v", tc, w.Header())
		}
	}
}
