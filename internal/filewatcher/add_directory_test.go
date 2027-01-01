package filewatcher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddDirectorySkipsUnreadableSubdir(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root can read every directory, so none is unreadable")
	}

	fw, err := NewFileWatcher(nil)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer func() { _ = fw.Close() }()

	root := t.TempDir()

	for _, dir := range []string{"ok", "locked"} {
		err = os.MkdirAll(filepath.Join(root, dir), 0o700)

		if err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}

	locked := filepath.Join(root, "locked")

	err = os.Chmod(locked, 0o000)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	// A directory needs its execute bit so that t.TempDir can remove it.
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) }) // #nosec G302 -- see above

	err = fw.addDirectory(root)

	if err != nil {
		t.Fatalf("expected the unreadable subdirectory to be skipped, got: %s", err.Error())
	}
}
