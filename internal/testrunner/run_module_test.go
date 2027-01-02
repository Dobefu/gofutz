package testrunner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Dobefu/gofutz/internal/exclude"
)

// writeGoModule writes a small Go module, with module path example.com/m, and
// returns its root. The pkg/a package has tests, pkg/b has none, and skip is
// meant to be excluded.
func writeGoModule(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	files := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		"pkg/a/a.go": "package a\n\n" +
			"func A(x int) int {\n\tif x > 0 {\n\t\treturn x\n\t}\n\n\treturn -x\n}\n",
		"pkg/a/a_test.go": "package a\n\nimport \"testing\"\n\n" +
			"func TestA(t *testing.T) {\n\tif A(1) != 1 {\n\t\tt.Fatal(\"bad\")\n\t}\n}\n",
		"pkg/b/b.go": "package b\n\nfunc B() int { return 2 }\n",
		"skip/s.go":  "package skip\n\nfunc S() int { return 3 }\n",
	}

	for name, content := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}

		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}

	return root
}

func goPathForTest(t *testing.T) string {
	t.Helper()

	goPath, err := exec.LookPath("go")

	if err != nil {
		t.Skip("go command not found")
	}

	return goPath
}

func TestGetTestTargetsWithoutPatterns(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: nil,
	}

	targets, err := runner.getTestTargets(context.Background(), t.TempDir())

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if !slices.Equal(targets, []string{"./..."}) {
		t.Fatalf("expected ./..., got %v", targets)
	}
}

func TestGetTestTargetsWithPatterns(t *testing.T) {
	t.Parallel()

	root := writeGoModule(t)
	goPathForTest(t)

	excluder, err := exclude.New(root, "example.com/m", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: excluder,
	}

	targets, err := runner.getTestTargets(context.Background(), root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if !slices.Contains(targets, "example.com/m/pkg/a") || !slices.Contains(targets, "example.com/m/pkg/b") {
		t.Fatalf("expected pkg/a and pkg/b to be targets, got %v", targets)
	}

	if slices.Contains(targets, "example.com/m/skip") {
		t.Fatalf("expected skip to be excluded, got %v", targets)
	}
}

func TestGetTestTargetsMissingDir(t *testing.T) {
	t.Parallel()

	goPathForTest(t)

	excluder, err := exclude.New(t.TempDir(), "example.com/m", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: excluder,
	}

	_, err = runner.getTestTargets(context.Background(), filepath.Join(t.TempDir(), "missing"))

	if err == nil {
		t.Fatalf("expected an error for a missing directory")
	}
}

func TestRunModule(t *testing.T) {
	t.Parallel()

	root := writeGoModule(t)
	goPath := goPathForTest(t)

	excluder, err := exclude.New(root, "example.com/m", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: excluder,
	}

	result := moduleTests{} // nolint:exhaustruct_v5
	packages := []packageResult{}

	err = runner.runModule(
		context.Background(),
		goPath,
		root,
		nil,
		&result,
		func(pkg packageResult) {
			packages = append(packages, pkg)
		},
	)

	defer removeProfiles(result.profiles)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if !result.tested {
		t.Fatalf("expected the module to be tested")
	}

	if len(packages) != 2 {
		t.Fatalf("expected 2 packages to be run, got %d", len(packages))
	}

	for _, pkg := range packages {
		if pkg.dir != root {
			t.Errorf("expected the package to run in %s, got %s", root, pkg.dir)
		}
	}

	// pkg/a has tests, so its profile has coverage. go test also writes a
	// header-only profile for pkg/b, which hasCoverage counts as well.
	if len(result.profiles) < 1 {
		t.Fatalf("expected at least 1 coverage profile, got %d", len(result.profiles))
	}
}

func TestRunModuleCancelled(t *testing.T) {
	t.Parallel()

	root := writeGoModule(t)
	goPath := goPathForTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: nil,
	}

	result := moduleTests{} // nolint:exhaustruct_v5
	called := false

	err := runner.runModule(ctx, goPath, root, nil, &result, func(_ packageResult) {
		called = true
	})

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if called {
		t.Fatalf("expected no package to run after cancellation")
	}
}

func TestStreamPackageEndToEnd(t *testing.T) {
	t.Parallel()

	root := writeGoModule(t)
	goPath := goPathForTest(t)

	profile, err := os.CreateTemp("", "coverage-test.out")

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	_ = profile.Close()
	defer func() { _ = os.Remove(profile.Name()) }()

	output, runErr := runGoTest(
		context.Background(),
		goPath,
		root,
		[]string{"./pkg/a"},
		profile.Name(),
		nil,
		nil,
	)

	if runErr != nil {
		t.Fatalf("expected the tests to pass, got: %s\n%s", runErr.Error(), output)
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"example.com/m/pkg/a/a.go": newStreamFile("example.com/m/pkg/a/a.go", TestStatusRunning, -1),
		},
	}

	completed := []File{}

	runner.streamPackage(packageResult{
		dir:         root,
		profilePath: profile.Name(),
		output:      output,
		runErr:      nil,
		percentages: nil,
		analysisErr: nil,
	}, func(file File) error {
		completed = append(completed, file)

		return nil
	})

	if len(completed) != 1 || completed[0].Name != "example.com/m/pkg/a/a.go" {
		t.Fatalf("expected pkg/a/a.go to complete, got %v", completed)
	}

	if completed[0].Status != TestStatusPassed {
		t.Fatalf("expected the file to pass, got status %d", completed[0].Status)
	}

	if completed[0].Coverage <= 0 {
		t.Fatalf("expected some coverage, got %f", completed[0].Coverage)
	}
}

func TestStreamPackageMissingProfile(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{},
	}

	called := false

	runner.streamPackage(packageResult{
		dir:         t.TempDir(),
		profilePath: filepath.Join(t.TempDir(), "missing.out"),
		output:      nil,
		runErr:      nil,
		percentages: nil,
		analysisErr: nil,
	}, func(_ File) error {
		called = true

		return nil
	})

	if called {
		t.Fatalf("expected no callbacks for a missing profile")
	}
}

func TestStreamPackageEmptyProfile(t *testing.T) {
	t.Parallel()

	profile := filepath.Join(t.TempDir(), "empty.out")

	if err := os.WriteFile(profile, []byte{}, 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{},
	}

	called := false

	runner.streamPackage(packageResult{
		dir:         t.TempDir(),
		profilePath: profile,
		output:      nil,
		runErr:      nil,
		percentages: nil,
		analysisErr: nil,
	}, func(_ File) error {
		called = true

		return nil
	})

	if called {
		t.Fatalf("expected no callbacks for an empty profile")
	}
}
