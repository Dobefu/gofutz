package testrunner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/alecthomas/chroma/v2/lexers"
)

// SetCoverageSources sets the coverage sources that the test runs write.
func (t *TestRunner) SetCoverageSources(sources []config.Source) {
	t.mu.Lock()
	t.sources = sources
	t.mu.Unlock()
}

// getCoverageSources gets the coverage sources that the test runs write.
func (t *TestRunner) getCoverageSources() []config.Source {
	t.mu.Lock()
	defer t.mu.Unlock()

	return append([]config.Source{}, t.sources...)
}

// createSourceFiles creates an empty file for each source. It returns the
// paths of the files, and the environment that points each source's variable
// at its file.
func createSourceFiles(sources []config.Source) ([]string, []string, error) {
	paths := []string{}
	env := []string{}

	for _, source := range sources {
		file, err := os.CreateTemp("", "coverage-source.out")

		if err != nil {
			removeSourceFiles(paths)

			return nil, nil, fmt.Errorf("could not create coverage source file: %w", err)
		}

		_ = file.Close()

		paths = append(paths, file.Name())
		env = append(env, fmt.Sprintf("%s=%s", source.Env, file.Name()))
	}

	return paths, env, nil
}

// removeSourceFiles removes the files of the sources.
func removeSourceFiles(paths []string) {
	for _, path := range paths {
		_ = os.Remove(path)
	}
}

// readSourceCoverage parses the lcov files into coverage lines. A file that
// can't be parsed is logged and skipped. The lines of excluded files are left
// out, and each file name is relative to root, the module root.
func (t *TestRunner) readSourceCoverage(root string, paths []string) []CoverageLine {
	lines := []CoverageLine{}

	for _, path := range paths {
		parsed, err := ParseLCOV(path)

		if err != nil {
			slog.Error(fmt.Sprintf("could not parse coverage source: %s", err.Error()))

			continue
		}

		for _, line := range parsed {
			line.File = sourceFileName(root, line.File)

			if !isWithinRoot(root, line.File) {
				slog.Error(fmt.Sprintf("skipping coverage source file outside the module: %s", line.File))

				continue
			}

			if t.excluder.ExcludesPath(filepath.Join(root, line.File), false) {
				continue
			}

			lines = append(lines, line)
		}
	}

	return lines
}

// isWithinRoot reports whether name, relative to root, stays inside root. A name
// with ".." that climbs above root, or an absolute name, is outside.
func isWithinRoot(root string, name string) bool {
	if filepath.IsAbs(filepath.FromSlash(name)) {
		return false
	}

	rel, err := filepath.Rel(root, filepath.Join(root, filepath.FromSlash(name)))

	if err != nil {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// sourceFileName returns the name of a file in a coverage source, relative to
// root and with slashes. A file outside root keeps its path.
func sourceFileName(root string, name string) string {
	if !filepath.IsAbs(name) {
		return filepath.ToSlash(filepath.Clean(name))
	}

	rel, err := filepath.Rel(root, name)

	if err != nil {
		return filepath.ToSlash(name)
	}

	return filepath.ToSlash(rel)
}

// registerSourceFiles adds the files of the coverage lines to the files of the
// runner, with their code, so they are shown like Go files. The names are
// relative to root, the module root. Files that an earlier run registered, and
// that the lines no longer have, are removed.
func (t *TestRunner) registerSourceFiles(root string, lines []CoverageLine) {
	names := make(map[string]bool)

	for _, line := range lines {
		names[line.File] = true
	}

	t.mu.Lock()

	for _, name := range t.sourceNames {
		if !names[name] {
			delete(t.files, name)
		}
	}

	t.mu.Unlock()

	registered := []string{}

	for name := range names {
		file, err := newSourceFile(root, name)

		if err != nil {
			slog.Error(err.Error())

			continue
		}

		t.mu.Lock()
		t.files[name] = file
		t.mu.Unlock()

		registered = append(registered, name)
	}

	t.mu.Lock()
	t.sourceNames = registered
	t.mu.Unlock()
}

// newSourceFile reads a source file, and makes the File that shows it.
func newSourceFile(root string, name string) (File, error) {
	if !isWithinRoot(root, name) {
		return File{}, fmt.Errorf("coverage source file %s is outside the module", name)
	}

	// The name is checked to be inside root, and it comes from a coverage source
	// that the test run wrote.
	code, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))) // #nosec G304

	if err != nil {
		return File{}, fmt.Errorf("could not read coverage source file %s: %w", name, err)
	}

	language := "text"

	if lexer := lexers.Match(name); lexer != nil {
		language = lexer.Config().Name
	}

	return File{
		Name:            name,
		Functions:       []Function{},
		Code:            string(code),
		HighlightedCode: HighlightCode(language, string(code)),
		Status:          TestStatusPending,
		Coverage:        -1,
		CoveredLines:    []Line{},
	}, nil
}
