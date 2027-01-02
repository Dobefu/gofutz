package ws

import (
	"net/http/httptest"
	"testing"
)

func TestCheckOrigin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		origin   string
		expected bool
	}{
		{name: "no origin", origin: "", expected: true},
		{name: "same local origin", origin: "http://127.0.0.1:7357", expected: true},
		{name: "other site", origin: "https://evil.example", expected: false},
		{name: "local but other port", origin: "http://127.0.0.1:9999", expected: false},
		{name: "null origin", origin: "null", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest("GET", "/ws", nil)
			req.Host = "127.0.0.1:7357"

			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			if got := checkOrigin(req); got != tt.expected {
				t.Errorf("checkOrigin(%q) = %v, expected %v", tt.origin, got, tt.expected)
			}
		})
	}
}
