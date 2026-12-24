// Package exclude provides matching for paths excluded from gofutz.
package exclude

import (
	"fmt"
	"log/slog"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

// Matcher decides whether paths in a Go module are excluded.
//
// A nil *Matcher is valid and excludes nothing.
type Matcher struct {
	root       string
	moduleName string
	verbose    bool
	patterns   []pattern
	mu         sync.Mutex
}

type pattern struct {
	raw      string
	glob     string
	dirOnly  bool
	anchored bool
	matched  bool
}

// New creates a matcher for a module.
//
// root is the directory containing go.mod. moduleName is the module path and
// is used to match coverage file names, which are reported as import paths.
// Patterns with a trailing slash only match directories. Patterns that
// contain a slash are matched against the path relative to root. All other
// patterns are matched against the name of any file or directory.
func New(
	root string,
	moduleName string,
	rawPatterns []string,
	verbose bool,
) (*Matcher, error) {
	m := &Matcher{
		root:       filepath.Clean(root),
		moduleName: moduleName,
		verbose:    verbose,
		patterns:   []pattern{},
		mu:         sync.Mutex{},
	}

	for _, raw := range rawPatterns {
		p, err := newPattern(raw)

		if err != nil {
			return nil, err
		}

		m.patterns = append(m.patterns, p)

		// A file pattern such as *.gen.go also excludes its test variant.
		if !p.dirOnly && strings.HasSuffix(p.glob, ".go") {
			variant := pattern{
				raw:      raw,
				glob:     strings.TrimSuffix(p.glob, ".go") + "_test.go",
				dirOnly:  false,
				anchored: p.anchored,
				matched:  false,
			}

			m.patterns = append(m.patterns, variant)
		}
	}

	return m, nil
}

func newPattern(raw string) (pattern, error) {
	glob := strings.TrimSpace(raw)
	dirOnly := strings.HasSuffix(glob, "/")
	glob = strings.TrimSuffix(glob, "/")
	glob = filepath.ToSlash(glob)
	glob = strings.TrimPrefix(glob, "./")

	if glob == "" {
		return pattern{}, fmt.Errorf("empty exclude pattern: %q", raw)
	}

	_, err := path.Match(glob, "")

	if err != nil {
		return pattern{}, fmt.Errorf("invalid exclude pattern %q: %s", raw, err.Error())
	}

	return pattern{
		raw:      raw,
		glob:     glob,
		dirOnly:  dirOnly,
		anchored: strings.Contains(glob, "/"),
		matched:  false,
	}, nil
}

// HasPatterns reports whether the matcher has any patterns.
func (m *Matcher) HasPatterns() bool {
	if m == nil {
		return false
	}

	return len(m.patterns) > 0
}

// ExcludesPath reports whether an absolute path is excluded.
//
// If a directory is excluded, everything beneath it is excluded too.
func (m *Matcher) ExcludesPath(absPath string, isDir bool) bool {
	if m == nil {
		return false
	}

	rel, err := filepath.Rel(m.root, absPath)

	if err != nil {
		return false
	}

	return m.excludesRel(filepath.ToSlash(rel), isDir)
}

// ExcludesImportPath reports whether a package or file import path is
// excluded. The import path must start with the module name.
//
// Package import paths are treated as directories and file paths as files.
func (m *Matcher) ExcludesImportPath(importPath string, isDir bool) bool {
	if m == nil {
		return false
	}

	rel := importPath

	if m.moduleName != "" {
		after, hasPrefix := strings.CutPrefix(importPath, m.moduleName)

		if !hasPrefix {
			return false
		}

		rel = strings.TrimPrefix(after, "/")
	}

	return m.excludesRel(rel, isDir)
}

func (m *Matcher) excludesRel(rel string, isDir bool) bool {
	rel = strings.TrimPrefix(path.Clean(rel), "./")

	if rel == "" || rel == "." {
		return false
	}

	parts := strings.Split(rel, "/")

	for i, part := range parts {
		isLast := i == len(parts)-1
		partIsDir := !isLast || isDir
		prefix := strings.Join(parts[:i+1], "/")

		if m.matchPart(prefix, part, partIsDir) {
			return true
		}
	}

	return false
}

func (m *Matcher) matchPart(prefix, name string, isDir bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	excluded := false

	for i := range m.patterns {
		p := &m.patterns[i]

		if p.dirOnly && !isDir {
			continue
		}

		target := name

		if p.anchored {
			target = prefix
		}

		ok, err := path.Match(p.glob, target)

		if err != nil || !ok {
			continue
		}

		p.matched = true
		excluded = true
	}

	return excluded
}

// LogExcluded logs an excluded path when verbose output is enabled.
func (m *Matcher) LogExcluded(absPath string) {
	if m == nil || !m.verbose {
		return
	}

	slog.Info(fmt.Sprintf("Excluded %s", absPath))
}

// Unmatched returns the raw patterns that have not matched any path so far.
func (m *Matcher) Unmatched() []string {
	if m == nil {
		return []string{}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// A raw pattern can produce several entries (e.g. a test variant), so it
	// counts as matched if any of its entries matched.
	matchedRaw := map[string]bool{}

	for _, p := range m.patterns {
		if p.matched {
			matchedRaw[p.raw] = true
		}
	}

	unmatched := []string{}
	seen := map[string]bool{}

	for _, p := range m.patterns {
		if matchedRaw[p.raw] || seen[p.raw] {
			continue
		}

		seen[p.raw] = true
		unmatched = append(unmatched, p.raw)
	}

	return unmatched
}
