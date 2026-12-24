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

	files := []string{}

	err = filepath.Walk(cwd, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if isExcludedEntry(excluder, cwd, path, info.IsDir()) {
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

		files = append(files, strings.TrimPrefix(path, fmt.Sprintf("%s/", cwd)))

		return nil
	})

	if err != nil {
		return []string{}, fmt.Errorf("could not find any files: %s", err.Error())
	}

	for _, pattern := range excluder.Unmatched() {
		slog.Warn(fmt.Sprintf("Exclude pattern matched nothing: %s", pattern))
	}

	return files, nil
}

// isSourceFile reports whether a path is a Go source file, excluding tests.
func isSourceFile(path string) (bool, error) {
	isFile, err := filepath.Match(
		filepath.Join(path, "..", "*.go"),
		path,
	)

	if err != nil {
		return false, err
	}

	return isFile && !strings.HasSuffix(path, "_test.go"), nil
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
