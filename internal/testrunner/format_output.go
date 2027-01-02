package testrunner

import (
	"encoding/json"
	"strings"
)

// FormatTestOutput turns the output of a run into plain text. Lines of
// "go test -json" output are replaced by their text, and empty events are
// dropped. Lines that aren't JSON are kept as they are.
func FormatTestOutput(raw string) string {
	lines := []string{}

	for line := range strings.SplitSeq(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}

		var event TestEvent

		if err := json.Unmarshal([]byte(line), &event); err != nil || event.Action == "" {
			lines = append(lines, line)

			continue
		}

		if event.Output != "" {
			lines = append(lines, strings.TrimRight(event.Output, "\n"))
		}
	}

	return strings.Join(lines, "\n")
}
