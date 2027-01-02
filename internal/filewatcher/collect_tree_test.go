package filewatcher

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Dobefu/gofutz/internal/exclude"
)

// writeTree creates the given files under root, with their content.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}

		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}
}

func TestTreeCollectFilesSkipsExcludedAndTests(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"main.go":       "package main\n",
		"main_test.go":  "package main\n",
		"notes.txt":     "not code\n",
		"sub/x.go":      "package sub\n",
		"vendor/v/v.go": "package v\n",
	})

	excluder, err := exclude.New(root, "example.com/m", []string{"vendor/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	files, err := collectFiles(root, excluder)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	slices.Sort(files)

	expected := []string{"main.go", "sub/x.go"}

	if !slices.Equal(files, expected) {
		t.Fatalf("expected %v, got %v", expected, files)
	}
}

func TestTreeCollectFilesWithoutExcluder(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTree(t, root, map[string]string{"vendor/v/v.go": "package v\n"})

	files, err := collectFiles(root, nil)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if !slices.Equal(files, []string{"vendor/v/v.go"}) {
		t.Fatalf("expected the vendored file without an excluder, got %v", files)
	}
}

func TestTreeCollectFilesMissingRoot(t *testing.T) {
	t.Parallel()

	if _, err := collectFiles(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatalf("expected an error for a missing root")
	}
}

func TestTreeIsSourceFile(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"/mod/a.go":      true,
		"/mod/a_test.go": false,
		"/mod/a.txt":     false,
		"/mod/sub/b.go":  true,
	}

	for path, expected := range tests {
		got, err := isSourceFile(path)

		if err != nil {
			t.Fatalf("isSourceFile(%q): expected no error, got: %s", path, err.Error())
		}

		if got != expected {
			t.Errorf("isSourceFile(%q) = %v, expected %v", path, got, expected)
		}
	}
}

func TestTreeIsExcludedEntryNeverExcludesRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	excluder, err := exclude.New(root, "example.com/m", []string{"*"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if isExcludedEntry(excluder, root, root, true) {
		t.Fatalf("expected the working directory itself never to be excluded")
	}

	if !isExcludedEntry(excluder, root, filepath.Join(root, "x.go"), false) {
		t.Fatalf("expected a matching file to be excluded")
	}
}

func TestTreeSkipUnreadableModulePath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	if err := skipUnreadable(root, root, nil, os.ErrPermission); err == nil {
		t.Fatalf("expected the root error to be returned")
	}

	if err := skipUnreadable(root, filepath.Join(root, "d"), nil, os.ErrPermission); err != nil {
		t.Fatalf("expected an unreadable path to be skipped, got %v", err)
	}
}

// TestCollectAllFilesUsesWorkingDirectory checks that the files are collected
// from the working directory. It changes the directory, so it isn't parallel.
func TestTreeCollectAllFilesUsesWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"a.go": "package a\n"})
	t.Chdir(root)

	files, err := CollectAllFiles(nil)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if !slices.Equal(files, []string{"a.go"}) {
		t.Fatalf("expected [a.go], got %v", files)
	}
}

// TestTreeCollectsDirectoryNamesWithGlobCharacters checks that a directory whose
// name has glob characters still has its Go files collected.
func TestTreeCollectsDirectoryNamesWithGlobCharacters(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"my[dir]/a.go": "package a\n",
		"star*/b.go":   "package b\n",
	})

	files, err := collectFiles(root, nil)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	slices.Sort(files)

	if !slices.Equal(files, []string{"my[dir]/a.go", "star*/b.go"}) {
		t.Fatalf("expected both files, got %v", files)
	}
}
