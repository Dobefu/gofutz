package testrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsWithinRoot(t *testing.T) {
	t.Parallel()

	root := filepath.Join("/", "mod")
	tests := map[string]bool{
		"pkg/a.go":          true,
		"a/../b.go":         true,
		"../secret.go":      false,
		"a/../../secret.go": false,
		"/etc/passwd":       false,
		"..":                false,
	}

	for name, expected := range tests {
		if got := isWithinRoot(root, name); got != expected {
			t.Errorf("isWithinRoot(%q) = %v, expected %v", name, got, expected)
		}
	}
}

// TestParseCoverageDottedPath checks that a number in the file name, such as
// v2.1, isn't read as a position.
func TestParseCoverageDottedPath(t *testing.T) {
	t.Parallel()

	profile := filepath.Join(t.TempDir(), "c.out")
	content := "mode: set\nexample.com/lib/v2.1/x.go:10.2,12.3 2 1\n"

	if err := os.WriteFile(profile, []byte(content), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{} // nolint:exhaustruct_v5
	lines, err := runner.ParseCoverage(profile)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if len(lines) != 1 || lines[0].StartLine != 10 || lines[0].StartColumn != 2 ||
		lines[0].EndLine != 12 || lines[0].EndColumn != 3 {
		t.Fatalf("expected the position 10.2-12.3, got %+v", lines)
	}

	if lines[0].File != "example.com/lib/v2.1/x.go" {
		t.Fatalf("expected the file name to be kept, got %s", lines[0].File)
	}
}

func TestParseCoverageMissingFileName(t *testing.T) {
	t.Parallel()

	profile := filepath.Join(t.TempDir(), "c.out")

	if err := os.WriteFile(profile, []byte("mode: set\nno-colon 1.1,2.2 1 1\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{} // nolint:exhaustruct_v5

	if _, err := runner.ParseCoverage(profile); err == nil || !strings.Contains(err.Error(), "file name") {
		t.Fatalf("expected a missing file name error, got %v", err)
	}
}

// TestReleaseCancelKeepsNewerRun checks that a finished run doesn't clear the
// cancel function of a newer run, so Stop still works.
func TestReleaseCancelKeepsNewerRun(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		cancelFunc: func() {},
		runID:      2,
	}

	runner.releaseCancel(1)

	if runner.cancelFunc == nil {
		t.Fatalf("expected the newer run's cancel function to be kept")
	}

	runner.releaseCancel(2)

	if runner.cancelFunc != nil {
		t.Fatalf("expected the current run's cancel function to be cleared")
	}
}
