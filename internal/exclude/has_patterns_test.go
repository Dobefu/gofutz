package exclude

import (
	"testing"
)

func TestHasPatterns(t *testing.T) {
	t.Parallel()

	withPatterns, err := New(t.TempDir(), "", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	withoutPatterns, err := New(t.TempDir(), "", []string{}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	tests := []struct {
		name     string
		matcher  *Matcher
		expected bool
	}{
		{name: "nil matcher", matcher: nil, expected: false},
		{name: "no patterns", matcher: withoutPatterns, expected: false},
		{name: "with patterns", matcher: withPatterns, expected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.matcher.HasPatterns(); got != test.expected {
				t.Fatalf("expected %t, got %t", test.expected, got)
			}
		})
	}
}
