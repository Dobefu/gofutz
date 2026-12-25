package testrunner

import (
	"os"
	"path/filepath"
	"strings"
)

// modePrefix starts the line of a coverage profile that gives its mode.
const modePrefix = "mode: "

// mergeCoverageProfiles writes the coverage profiles in srcs to dst, as one
// profile. The mode comes from the first profile that has one, and the entries
// of every profile follow in order.
func mergeCoverageProfiles(dst string, srcs []string) error {
	mode := ""
	entries := []string{}

	for _, src := range srcs {
		content, err := os.ReadFile(filepath.Clean(src))

		if err != nil {
			return err
		}

		profileMode, profileEntries := splitProfile(string(content))

		if mode == "" {
			mode = profileMode
		}

		entries = append(entries, profileEntries...)
	}

	if mode == "" {
		mode = "set"
	}

	lines := append([]string{modePrefix + mode}, entries...)

	return os.WriteFile(
		filepath.Clean(dst),
		[]byte(strings.Join(lines, "\n")+"\n"),
		0o600,
	)
}

// splitProfile returns the mode of a coverage profile and its entries. Blank
// lines are skipped.
func splitProfile(content string) (string, []string) {
	mode := ""
	entries := []string{}

	for line := range strings.SplitSeq(content, "\n") {
		if line == "" {
			continue
		}

		after, isMode := strings.CutPrefix(line, modePrefix)

		if isMode {
			mode = after

			continue
		}

		entries = append(entries, line)
	}

	return mode, entries
}
