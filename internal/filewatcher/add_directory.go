package filewatcher

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

func (fw *FileWatcher) addDirectory(dir string) error {
	err := fw.watcher.Add(dir)

	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		subDir := filepath.Join(dir, entry.Name())

		if fw.excluder.ExcludesPath(subDir, true) {
			fw.excluder.LogExcluded(subDir)

			continue
		}

		// A subdirectory that can't be watched is logged and skipped, so one
		// unreadable directory doesn't stop the others from being watched.
		err = fw.addDirectory(subDir)

		if err != nil {
			slog.Warn(fmt.Sprintf("Not watching %s: %s", subDir, err.Error()))
		}
	}

	return nil
}
