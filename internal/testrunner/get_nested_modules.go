package testrunner

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// getNestedModules returns the directories below root that have their own
// go.mod. Excluded directories, hidden directories, testdata, vendor, and
// node_modules are skipped, as the go command and the exclusions skip them.
func (t *TestRunner) getNestedModules(root string) ([]string, error) {
	modules := []string{}

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !entry.IsDir() || path == root {
			return nil
		}

		if t.skipsNestedDir(path, entry.Name()) {
			return filepath.SkipDir
		}

		_, err = os.Stat(filepath.Join(path, "go.mod"))

		if err == nil {
			modules = append(modules, path)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return modules, nil
}

// skipsNestedDir reports whether the walk should not enter the directory at
// path, named name.
func (t *TestRunner) skipsNestedDir(path string, name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}

	switch name {
	case "testdata", "vendor", "node_modules":
		return true
	}

	return t.excluder.ExcludesPath(path, true)
}
