package localhost

import "testing"

func TestIsLocalHost(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"localhost:7357":     true,
		"127.0.0.1:7357":     true,
		"[::1]:7357":         true,
		"LOCALHOST":          true,
		"evil.com:7357":      false,
		"127.0.0.1.evil.com": false,
		"":                   false,
	}

	for host, expected := range tests {
		if got := IsLocalHost(host); got != expected {
			t.Errorf("IsLocalHost(%q) = %v, expected %v", host, got, expected)
		}
	}
}
