package filewatcher

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/Dobefu/gofutz/internal/exclude"
)

// CollectAllFiles collects all files, skipping excluded paths.
func CollectAllFiles(excluder *exclude.Matcher) ([]string, error) {
	cwd, err := os.Getwd()

	if err != nil {
		return []string{}, fmt.Errorf(
			"could not get current working directory: %s",
			err.Error(),
		)
	}

	files, err := collectFiles(cwd, excluder)

	if err != nil {
		return []string{}, fmt.Errorf("could not find any files: %s", err.Error())
	}

	for _, pattern := range excluder.Unmatched() {
		slog.Warn(fmt.Sprintf("Exclude pattern matched nothing: %s", pattern))
	}

	return files, nil
}

// collectFiles walks root and returns its Go source files, relative to root. A
// path that can't be read is logged and skipped, so one unreadable path doesn't
// stop the walk. Only an error at root is returned.
func collectFiles(root string, excluder *exclude.Matcher) ([]string, error) {
	files := []string{}

	err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return skipUnreadable(root, path, info, err)
		}

		if isExcludedEntry(excluder, root, path, info.IsDir()) {
			if info.IsDir() {
				return filepath.SkipDir
			}

			return nil
		}

		if info.IsDir() {
			return nil
		}

		isSource, err := isSourceFile(path)

		if err != nil || !isSource {
			return err
		}

		files = append(files, strings.TrimPrefix(path, fmt.Sprintf("%s/", root)))

		return nil
	})

	return files, err
}

// skipUnreadable logs a path that can't be read and skips it. A directory is
// skipped with its contents. The root itself is still an error.
func skipUnreadable(root string, path string, info fs.FileInfo, err error) error {
	if path == root {
		return err
	}

	slog.Warn(fmt.Sprintf("Skipping unreadable path %s: %s", path, err.Error()))

	if info != nil && info.IsDir() {
		return filepath.SkipDir
	}

	return nil
}

// isSourceFile reports whether a path is a Go source file, excluding tests.
func isSourceFile(path string) (bool, error) {
	// The name is checked as a suffix, not as a glob pattern. A glob built from
	// the path would read characters such as [ in a directory name as syntax.
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go"), nil
}

// isExcludedEntry reports whether a path found while walking cwd is excluded.
// The working directory itself is never excluded.
func isExcludedEntry(
	excluder *exclude.Matcher,
	cwd string,
	path string,
	isDir bool,
) bool {
	if path == cwd || !excluder.ExcludesPath(path, isDir) {
		return false
	}

	excluder.LogExcluded(path)

	return true
}
