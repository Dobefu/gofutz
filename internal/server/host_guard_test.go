package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardHost(t *testing.T) {
	t.Parallel()

	handler := guardHost(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	tests := map[string]int{
		"127.0.0.1:7357":       http.StatusOK,
		"localhost:7357":       http.StatusOK,
		"rebound.example:7357": http.StatusForbidden,
	}

	for host, expected := range tests {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = host
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != expected {
			t.Errorf("host %q: expected status %d, got %d", host, expected, rec.Code)
		}
	}
}
