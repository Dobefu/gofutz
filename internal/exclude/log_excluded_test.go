package exclude

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// This test replaces the default logger, so it doesn't run in parallel.
func TestLogExcluded(t *testing.T) { // nolint:paralleltest // changes global state
	tests := []struct {
		name     string
		matcher  *Matcher
		expected string
	}{
		{
			name:     "nil matcher logs nothing",
			matcher:  nil,
			expected: "",
		},
		{
			name: "not verbose logs nothing",
			matcher: &Matcher{ // nolint:exhaustruct_v5
				verbose: false,
			},
			expected: "",
		},
		{
			name: "verbose logs the path",
			matcher: &Matcher{ // nolint:exhaustruct_v5
				verbose: true,
			},
			expected: "Excluded /some/path.go",
		},
	}

	for _, test := range tests { // nolint:paralleltest // changes global state
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer

			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			test.matcher.LogExcluded("/some/path.go")

			output := buf.String()

			if test.expected == "" {
				if output != "" {
					t.Fatalf("expected no log output, got %s", output)
				}

				return
			}

			if !strings.Contains(output, test.expected) {
				t.Fatalf("expected log output to contain %q, got %s", test.expected, output)
			}
		})
	}
}
