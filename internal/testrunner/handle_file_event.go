package testrunner

import (
	"strings"
	"time"
)

func (t *TestRunner) handleFileEvent(path, operation string) {
	if !strings.HasSuffix(path, ".go") {
		return
	}

	if t.excluder.ExcludesPath(path, false) {
		return
	}

	if operation == "CHMOD" || operation == "RENAME" {
		return
	}

	t.mu.Lock()
	timer, hasTimer := t.debounceFiles[path]

	if hasTimer {
		timer.Stop()
	}

	t.debounceFiles[path] = time.AfterFunc(t.debounceDuration, func() {
		// The file is always processed, so the dashboard shows the change even
		// while a run is going. The run itself is started once it finishes.
		t.processFileEvent(path, operation)

		t.mu.Lock()
		delete(t.debounceFiles, path)

		if t.isRunning {
			t.pendingFileChange = true
			t.mu.Unlock()

			return
		}

		callback := t.onFileChange
		t.mu.Unlock()

		if callback != nil {
			go callback()
		}
	})

	t.mu.Unlock()
}
