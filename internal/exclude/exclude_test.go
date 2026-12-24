package exclude

import (
	"path/filepath"
	"testing"
)

const testRoot = "/project"

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		patterns    []string
		expectError bool
	}{
		{
			name:        "valid patterns",
			patterns:    []string{"vendor/", "*.gen.go", "internal/tmp"},
			expectError: false,
		},
		{
			name:        "malformed glob",
			patterns:    []string{"[abc"},
			expectError: true,
		},
		{
			name:        "empty pattern",
			patterns:    []string{""},
			expectError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(testRoot, "example.com/mod", test.patterns, false)

			if test.expectError && err == nil {
				t.Fatalf("expected an error, got none")
			}

			if !test.expectError && err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}
		})
	}
}

func TestExcludesPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		patterns []string
		path     string
		isDir    bool
		expected bool
	}{
		{
			name:     "dir pattern matches at root",
			patterns: []string{"vendor/"},
			path:     "/project/vendor",
			isDir:    true,
			expected: true,
		},
		{
			name:     "dir pattern matches at any depth",
			patterns: []string{"vendor/"},
			path:     "/project/internal/vendor",
			isDir:    true,
			expected: true,
		},
		{
			name:     "files beneath excluded dir are excluded",
			patterns: []string{"vendor/"},
			path:     "/project/vendor/lib/x.go",
			isDir:    false,
			expected: true,
		},
		{
			name:     "dir pattern does not match a file of the same name",
			patterns: []string{"vendor/"},
			path:     "/project/vendor",
			isDir:    false,
			expected: false,
		},
		{
			name:     "slash optional for dir patterns",
			patterns: []string{"vendor"},
			path:     "/project/vendor",
			isDir:    true,
			expected: true,
		},
		{
			name:     "file glob matches at root",
			patterns: []string{"*.gen.go"},
			path:     "/project/a.gen.go",
			isDir:    false,
			expected: true,
		},
		{
			name:     "file glob matches at any depth",
			patterns: []string{"*.gen.go"},
			path:     "/project/internal/x/a.gen.go",
			isDir:    false,
			expected: true,
		},
		{
			name:     "file glob also excludes test variant",
			patterns: []string{"*.gen.go"},
			path:     "/project/a.gen_test.go",
			isDir:    false,
			expected: true,
		},
		{
			name:     "file glob does not match other files",
			patterns: []string{"*.gen.go"},
			path:     "/project/a.go",
			isDir:    false,
			expected: false,
		},
		{
			name:     "anchored pattern matches relative path",
			patterns: []string{"internal/tmp"},
			path:     "/project/internal/tmp",
			isDir:    true,
			expected: true,
		},
		{
			name:     "anchored pattern does not match elsewhere",
			patterns: []string{"internal/tmp"},
			path:     "/project/other/internal/tmp",
			isDir:    true,
			expected: false,
		},
		{
			name:     "nothing excluded without patterns",
			patterns: []string{},
			path:     "/project/vendor",
			isDir:    true,
			expected: false,
		},
		{
			name:     "root itself is never excluded",
			patterns: []string{"project"},
			path:     "/project",
			isDir:    true,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			m, err := New(testRoot, "example.com/mod", test.patterns, false)

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			result := m.ExcludesPath(filepath.FromSlash(test.path), test.isDir)

			if result != test.expected {
				t.Fatalf("expected %t, got %t", test.expected, result)
			}
		})
	}
}

func TestExcludesImportPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		importPath string
		isDir      bool
		expected   bool
	}{
		{
			name:       "excluded package",
			importPath: "example.com/mod/vendor/lib",
			isDir:      true,
			expected:   true,
		},
		{
			name:       "excluded coverage file",
			importPath: "example.com/mod/internal/x/a.gen.go",
			isDir:      false,
			expected:   true,
		},
		{
			name:       "kept coverage file",
			importPath: "example.com/mod/internal/x/a.go",
			isDir:      false,
			expected:   false,
		},
		{
			name:       "foreign import path is not excluded",
			importPath: "other.com/vendor/lib",
			isDir:      true,
			expected:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			m, err := New(testRoot, "example.com/mod", []string{"vendor/", "*.gen.go"}, false)

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			result := m.ExcludesImportPath(test.importPath, test.isDir)

			if result != test.expected {
				t.Fatalf("expected %t, got %t", test.expected, result)
			}
		})
	}
}

func TestNilMatcher(t *testing.T) {
	t.Parallel()

	var m *Matcher

	if m.HasPatterns() {
		t.Fatalf("expected no patterns for nil matcher")
	}

	if m.ExcludesPath("/project/vendor", true) {
		t.Fatalf("expected nil matcher to exclude nothing")
	}

	if m.ExcludesImportPath("example.com/mod/a.gen.go", false) {
		t.Fatalf("expected nil matcher to exclude nothing")
	}

	if len(m.Unmatched()) != 0 {
		t.Fatalf("expected no unmatched patterns for nil matcher")
	}
}

func TestUnmatched(t *testing.T) {
	t.Parallel()

	m, err := New(
		testRoot,
		"example.com/mod",
		[]string{"*.gen.go", "vendor/", "missing/"},
		false,
	)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	// Matches a.gen.go and a.gen_test.go, which use different entries.
	m.ExcludesPath(filepath.FromSlash("/project/a.gen.go"), false)
	m.ExcludesPath(filepath.FromSlash("/project/vendor"), true)

	unmatched := m.Unmatched()

	if len(unmatched) != 1 || unmatched[0] != "missing/" {
		t.Fatalf("expected [missing/], got %v", unmatched)
	}
}
