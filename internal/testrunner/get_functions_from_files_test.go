package testrunner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetFunctionsFromFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{
			name: "success",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cwd, err := os.Getwd()

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			functions, err := GetFunctionsFromFiles(
				[]string{filepath.Join(cwd, "get_functions_from_files.go")},
			)

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			if len(functions) == 0 {
				t.Fatalf("expected functions, got none")
			}
		})
	}
}

// TestGetFunctionsFromFilesSkipsBadFile checks that a file that can't be parsed
// is skipped, and the other files are still loaded.
func TestGetFunctionsFromFilesSkipsBadFile(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	files, err := GetFunctionsFromFiles([]string{
		os.DevNull,
		filepath.Join(cwd, "get_functions_from_files.go"),
	})

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if len(files) != 1 {
		t.Fatalf("expected only the good file to be loaded, got %d files", len(files))
	}
}
