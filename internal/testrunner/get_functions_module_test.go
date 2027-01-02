package testrunner

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGetFunctionsFromFilesUsesModuleName checks that the files are keyed by
// their import path. It changes the working directory, so it isn't parallel.
func TestGetFunctionsFromFilesUsesModuleName(t *testing.T) {
	root := writeGoModule(t)
	t.Chdir(root)

	files, err := GetFunctionsFromFiles([]string{"pkg/a/a.go"})

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	file, ok := files["example.com/m/pkg/a/a.go"]

	if !ok {
		t.Fatalf("expected the file under its import path, got %v", files)
	}

	if len(file.Functions) == 0 {
		t.Fatalf("expected the functions of the file")
	}
}

func TestGetFunctionsFromFilesMissingFile(t *testing.T) {
	t.Parallel()

	files, err := GetFunctionsFromFiles([]string{filepath.Join(t.TempDir(), "missing.go")})

	if err != nil {
		t.Fatalf("expected no error for a missing file, got: %s", err.Error())
	}

	if len(files) != 0 {
		t.Fatalf("expected no files, got %d", len(files))
	}
}

func TestExcludesPathRelativeIsNotExcluded(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "x.go"), []byte("package x\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{} // nolint:exhaustruct_v5

	if runner.excluder.ExcludesPath("relative/x.go", false) {
		t.Fatalf("expected a nil excluder to exclude nothing")
	}
}
