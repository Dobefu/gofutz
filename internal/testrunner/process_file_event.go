package testrunner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// processFileEvent updates the file of a change in the runner. The file is read
// and highlighted before the lock is taken, so the lock isn't held during I/O.
func (t *TestRunner) processFileEvent(path, operation string) {
	if strings.HasSuffix(path, "_test.go") {
		return
	}

	if t.excluder.ExcludesPath(path, false) {
		return
	}

	cwd, err := os.Getwd()

	if err != nil {
		slog.Error(err.Error())

		return
	}

	moduleName := GetModuleName(filepath.Join(cwd, "go.mod"))
	modulePath := fmt.Sprintf("%s%s", moduleName, strings.TrimPrefix(path, cwd))

	switch operation {
	case "CREATE":
		t.deleteFile(modulePath)

		fallthrough

	case "WRITE", "MODIFY", "RENAME":
		functions, code, err := GetFunctionsFromFile(path)

		if err != nil {
			slog.Error(err.Error())

			return
		}

		if len(functions) == 0 {
			t.deleteFile(modulePath)

			return
		}

		file := File{
			Name:            modulePath,
			Functions:       functions,
			Code:            code,
			HighlightedCode: HighlightCode("go", code),
			Status:          TestStatusPending,
			Coverage:        -1,
			CoveredLines:    []Line{},
		}

		t.mu.Lock()
		t.files[modulePath] = file
		t.mu.Unlock()

	case "REMOVE":
		t.deleteFile(modulePath)
	}
}

// deleteFile removes a file from the runner.
func (t *TestRunner) deleteFile(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.files, name)
}
