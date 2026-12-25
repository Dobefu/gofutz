package testrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testProfileOne and testProfileTwo are coverage profiles of two modules.
const (
	testProfileOne = "mode: set\na/a.go:1.1,2.2 1 1\n"
	testProfileTwo = "mode: set\nb/b.go:3.3,4.4 1 0\n"
)

// writeProfile writes content to a file in dir and returns its path.
func writeProfile(t *testing.T, dir string, name string, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	return path
}

// TestMergeCoverageProfiles checks that the profiles merge into one, with one
// mode line, and that empty profiles add nothing.
func TestMergeCoverageProfiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	one := writeProfile(t, dir, "one.out", testProfileOne)
	empty := writeProfile(t, dir, "empty.out", "")
	two := writeProfile(t, dir, "two.out", testProfileTwo)
	dst := filepath.Join(dir, "merged.out")

	if err := mergeCoverageProfiles(dst, []string{one, empty, two}); err != nil {
		t.Fatalf("mergeCoverageProfiles: %v", err)
	}

	got, err := os.ReadFile(filepath.Clean(dst))

	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	want := "mode: set\na/a.go:1.1,2.2 1 1\nb/b.go:3.3,4.4 1 0\n"

	if string(got) != want {
		t.Fatalf("merged profile = %q, want %q", got, want)
	}
}

// TestMergeCoverageProfilesWithoutMode checks that a merge of profiles with no
// mode line still writes a mode.
func TestMergeCoverageProfilesWithoutMode(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dst := filepath.Join(dir, "merged.out")

	if err := mergeCoverageProfiles(dst, nil); err != nil {
		t.Fatalf("mergeCoverageProfiles: %v", err)
	}

	got, err := os.ReadFile(filepath.Clean(dst))

	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	if !strings.HasPrefix(string(got), "mode: set") {
		t.Fatalf("merged profile = %q, want a mode line", got)
	}
}

// TestMergeCoverageProfilesReportsReadErrors checks that a missing profile is
// an error.
func TestMergeCoverageProfilesReportsReadErrors(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing.out")

	if err := mergeCoverageProfiles(filepath.Join(t.TempDir(), "m.out"), []string{missing}); err == nil {
		t.Fatal("mergeCoverageProfiles of a missing profile did not fail")
	}
}
