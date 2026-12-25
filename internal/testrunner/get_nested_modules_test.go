package testrunner

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Dobefu/gofutz/internal/exclude"
)

// writeModule creates a directory at root/dir with a go.mod file in it.
func writeModule(t *testing.T, root string, dir string) {
	t.Helper()

	path := filepath.Join(root, dir)

	if err := os.MkdirAll(path, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	if err := os.WriteFile(filepath.Join(path, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

// TestGetNestedModules checks that nested modules are found, and that excluded,
// hidden, testdata, vendor, and node_modules directories are skipped.
func TestGetNestedModules(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	writeModule(t, root, "internal/app")
	writeModule(t, root, "examples/minimal")
	writeModule(t, root, ".hidden/mod")
	writeModule(t, root, "_skipped/mod")
	writeModule(t, root, "testdata/mod")
	writeModule(t, root, "vendor/mod")
	writeModule(t, root, "node_modules/mod")

	excluder, err := exclude.New(root, "", []string{"examples/"}, false)

	if err != nil {
		t.Fatalf("exclude.New: %v", err)
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: excluder,
	}

	got, err := runner.getNestedModules(root)

	if err != nil {
		t.Fatalf("getNestedModules: %v", err)
	}

	want := []string{filepath.Join(root, "internal", "app")}

	if !slices.Equal(got, want) {
		t.Fatalf("getNestedModules = %v, want %v", got, want)
	}
}

// TestGetNestedModulesReportsWalkErrors checks that a missing root is an error.
func TestGetNestedModulesReportsWalkErrors(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: nil,
	}

	_, err := runner.getNestedModules(filepath.Join(t.TempDir(), "missing"))

	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("getNestedModules error = %v, want a missing directory", err)
	}
}
