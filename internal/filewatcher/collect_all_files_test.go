package filewatcher

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCollectAllFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{
			name: "regular test files",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			files, err := CollectAllFiles(nil)

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			if len(files) == 0 {
				t.Fatalf("expected files, got none")
			}
		})
	}
}

func writeSourceTree(t *testing.T, root string, names []string) {
	t.Helper()

	for _, name := range names {
		path := filepath.Join(root, name)

		err := os.MkdirAll(filepath.Dir(path), 0o700)

		if err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}

		err = os.WriteFile(path, []byte("package x\n"), 0o600)

		if err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}
}

func TestCollectFilesSkipsUnreadableDir(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root can read every directory, so none is unreadable")
	}

	root := t.TempDir()
	writeSourceTree(t, root, []string{"main.go", "sub/ok.go", "locked/hidden.go"})

	locked := filepath.Join(root, "locked")

	err := os.Chmod(locked, 0o000)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	// A directory needs its execute bit so that t.TempDir can remove it.
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) }) // #nosec G302 -- see above

	files, err := collectFiles(root, nil)

	if err != nil {
		t.Fatalf("expected the walk to continue past an unreadable directory, got: %s", err.Error())
	}

	expected := []string{"main.go", "sub/ok.go"}

	slices.Sort(files)

	if !slices.Equal(files, expected) {
		t.Fatalf("expected %v, got %v", expected, files)
	}
}

func TestCollectFilesMissingRoot(t *testing.T) {
	t.Parallel()

	_, err := collectFiles(filepath.Join(t.TempDir(), "missing"), nil)

	if err == nil {
		t.Fatalf("expected an error for a missing root, got none")
	}
}
