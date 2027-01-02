package testrunner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// GetFunctionsFromFiles gets all functions from the supplied files. A file that
// can't be read or parsed, such as one that is being edited, is logged and
// skipped, so the other files are still loaded.
func GetFunctionsFromFiles(files []string) (map[string]File, error) {
	cwd, err := os.Getwd()

	if err != nil {
		return map[string]File{}, err
	}

	moduleName := GetModuleName(filepath.Join(cwd, "go.mod"))

	allFunctions := map[string]File{}

	for _, file := range files {
		functions, code, err := GetFunctionsFromFile(file)

		if err != nil {
			slog.Error(fmt.Sprintf("could not get the functions of %s: %s", file, err.Error()))

			continue
		}

		if moduleName != "" {
			file = fmt.Sprintf("%s/%s", moduleName, file)
		}

		if len(functions) == 0 {
			continue
		}

		allFunctions[file] = File{
			Name:            file,
			Functions:       functions,
			Code:            code,
			HighlightedCode: HighlightCode("go", code),
			Status:          TestStatusPending,
			Coverage:        -1,
			CoveredLines:    []Line{},
		}
	}

	return allFunctions, nil
}
