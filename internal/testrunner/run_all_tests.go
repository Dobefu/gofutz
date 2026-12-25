package testrunner

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// RunAllTests runs all tests.
func (t *TestRunner) RunAllTests(
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	t.mu.Lock()

	if t.cancelFunc != nil {
		t.cancelFunc()
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.cancelFunc = cancel
	t.mu.Unlock()

	go t.doRunAllTests(
		ctx,
		testCompleteCallback,
		outputCallback,
		completionCallback,
	)
}

func (t *TestRunner) doRunAllTests(
	ctx context.Context,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	coverageFile, err := os.CreateTemp("", "coverage.out")

	if err != nil {
		slog.Error(fmt.Sprintf("could not create coverage file: %s", err.Error()))
		completionCallback()

		return
	}

	defer func() { _ = coverageFile.Close() }()
	defer func() { _ = os.Remove(coverageFile.Name()) }()

	startTime := time.Now()
	_ = outputCallback("Running all tests")

	goPath, err := exec.LookPath("go")

	if err != nil {
		slog.Error("go command not found")
		completionCallback()

		return
	}

	result, err := t.runAllModules(ctx, goPath, coverageFile.Name())
	defer removeProfiles(result.profiles)

	if ctx.Err() == context.Canceled {
		t.handleTestCancellation(outputCallback, completionCallback)

		return
	}

	if err != nil {
		_ = outputCallback(err.Error())
		completionCallback()

		return
	}

	if !result.tested {
		_ = outputCallback("no packages to test")
		completionCallback()

		return
	}

	if result.runErr != nil {
		t.handleTestFailure(
			result.output,
			result.runErr,
			testCompleteCallback,
			outputCallback,
			completionCallback,
		)

		return
	}

	t.handleTestSuccess(
		result.output,
		coverageFile.Name(),
		result.profiles,
		startTime,
		testCompleteCallback,
		outputCallback,
		completionCallback,
	)
}

// moduleTests is the result of running the tests of every Go module.
type moduleTests struct {
	// output is the output of every module's go test, in order.
	output []byte
	// runErr is the first failure of a module's go test, if any.
	runErr error
	// tested reports whether any module had packages to test.
	tested bool
	// profiles are the coverage profiles of the modules that were tested.
	profiles []moduleProfile
}

// moduleProfile is the coverage profile of the module in dir.
type moduleProfile struct {
	dir  string
	path string
}

// removeProfiles removes the coverage profiles of the modules.
func removeProfiles(profiles []moduleProfile) {
	for _, profile := range profiles {
		_ = os.Remove(profile.path)
	}
}

// profilePaths returns the paths of the coverage profiles.
func profilePaths(profiles []moduleProfile) []string {
	paths := make([]string, 0, len(profiles))

	for _, profile := range profiles {
		paths = append(paths, profile.path)
	}

	return paths
}

// runAllModules runs the tests of the module in the working directory, and of
// each nested module with its own go.mod. When every module passes, it merges
// their coverage into coverageFile. A nested module is run in its own directory,
// because go test doesn't reach into it from the root.
func (t *TestRunner) runAllModules(
	ctx context.Context,
	goPath string,
	coverageFile string,
) (moduleTests, error) {
	root, err := os.Getwd()

	if err != nil {
		return moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}, err
	}

	nested, err := t.getNestedModules(root)

	if err != nil {
		return moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}, err
	}

	result := moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}

	for _, dir := range append([]string{root}, nested...) {
		err := t.runModule(ctx, goPath, dir, &result)

		if ctx.Err() != nil {
			return result, nil
		}

		if err != nil {
			return result, err
		}
	}

	if result.tested && result.runErr == nil {
		err = mergeCoverageProfiles(coverageFile, profilePaths(result.profiles))

		if err != nil {
			return result, err
		}
	}

	return result, nil
}

// runModule runs the tests of the module in dir, if it has any packages. It
// adds its output and its coverage profile to result. It returns an error only
// when it can't list the packages or create the coverage file.
func (t *TestRunner) runModule(
	ctx context.Context,
	goPath string,
	dir string,
	result *moduleTests,
) error {
	targets, err := t.getTestTargets(ctx, dir)

	if err != nil {
		return err
	}

	if len(targets) == 0 {
		return nil
	}

	profile, err := os.CreateTemp("", "coverage-module.out")

	if err != nil {
		return fmt.Errorf("could not create coverage file: %w", err)
	}

	_ = profile.Close()

	result.profiles = append(result.profiles, moduleProfile{dir: dir, path: profile.Name()})
	result.tested = true

	output, err := runGoTest(ctx, goPath, dir, targets, profile.Name())
	result.output = append(result.output, output...)

	if err != nil && result.runErr == nil {
		result.runErr = err
	}

	return nil
}

// runGoTest runs go test on targets in the module in dir. It writes the coverage
// to profile and returns the output.
func runGoTest(
	ctx context.Context,
	goPath string,
	dir string,
	targets []string,
	profile string,
) ([]byte, error) {
	args := []string{
		"test",
		"-json",
		"-buildvcs",
		"-timeout",
		"30s",
		"-coverprofile",
		filepath.Clean(profile),
	}
	args = append(args, targets...)

	cmd := exec.CommandContext(ctx, // #nosec G204 - The temp directory is safe.
		filepath.Clean(goPath),
		args...,
	)
	cmd.Dir = dir

	return cmd.CombinedOutput()
}

func (t *TestRunner) handleTestCancellation(
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback("Tests stopped by user")

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()

	completionCallback()
}

func (t *TestRunner) handleTestFailure(
	output []byte,
	err error,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback(
		fmt.Sprintf(
			"tests failed: %s\n%s",
			err.Error(),
			t.ParseErrorFromOutput(string(output)),
		),
	)

	coverageLines := []CoverageLine{}
	coveragePercentages := make(map[string]map[string]float64)

	failingTests := t.parseFailedTestFilesFromOutput(string(output))

	err = t.sendCallbacks(
		testCompleteCallback,
		completionCallback,
		coverageLines,
		coveragePercentages,
		failingTests,
	)

	if err != nil {
		slog.Error(
			fmt.Sprintf(
				"could not send callbacks after test failure: %s",
				err.Error(),
			),
		)
	}

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()
}

func (t *TestRunner) handleTestSuccess(
	output []byte,
	coverageFileName string,
	profiles []moduleProfile,
	startTime time.Time,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback(string(output))
	_ = outputCallback(
		fmt.Sprintf("tests completed in %s", time.Since(startTime)),
	)

	filteredCoverageFile, err := t.filterCoverageProfile(coverageFileName)

	if err != nil {
		slog.Error(fmt.Sprintf("could not filter coverage: %s", err.Error()))

		return
	}

	defer func() { _ = os.Remove(filteredCoverageFile) }()

	coverageLines, err := t.ParseCoverage(filteredCoverageFile)

	if err != nil {
		slog.Error(fmt.Sprintf("could not parse coverage: %s", err.Error()))

		return
	}

	coveragePercentages, err := t.funcCoverageOfModules(profiles)

	if err != nil {
		slog.Error(
			fmt.Sprintf("could not get coverage percentages: %s", err.Error()),
		)

		return
	}

	t.SetCoverage(GetOverallCoveragePercentage(coverageLines))

	err = t.sendCallbacks(
		testCompleteCallback,
		completionCallback,
		coverageLines,
		coveragePercentages,
		nil,
	)

	if err != nil {
		slog.Error(fmt.Sprintf("could not send callbacks: %s", err.Error()))
	}

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()
}

func (t *TestRunner) sendCallbacks(
	testCompleteCallback func(file File) error,
	completionCallback func(),
	coverageLines []CoverageLine,
	coveragePercentages map[string]map[string]float64,
	failingTests map[string]bool,
) error {
	files := t.ParseCoverageLines(coverageLines, coveragePercentages)

	if len(failingTests) > 0 {
		t.coverage = -1
	}

	for i := range files {
		if failingTests != nil && failingTests[files[i].Name] {
			files[i].Status = TestStatusFailed
		}

		if len(failingTests) > 0 {
			files[i].Coverage = -1
			files[i].CoveredLines = []Line{}

			for j := range files[i].Functions {
				files[i].Functions[j].Result.Coverage = -1
			}
		}

		t.mu.Lock()
		t.files[files[i].Name] = files[i]
		t.mu.Unlock()
	}

	completionCallback()

	for _, file := range files {
		err := testCompleteCallback(file)

		if err != nil {
			slog.Error(err.Error())
		}
	}

	return nil
}

// funcCoverageOfModules gets the coverage of each function in the profiles of
// the modules. Each profile is analysed in its own module, because go tool
// cover only finds the packages of the module it runs in.
func (t *TestRunner) funcCoverageOfModules(
	profiles []moduleProfile,
) (map[string]map[string]float64, error) {
	percentages := make(map[string]map[string]float64)

	for _, profile := range profiles {
		filtered, err := t.filterCoverageProfile(profile.path)

		if err != nil {
			return nil, err
		}

		modulePercentages, err := t.GetFuncCoveragePercentages(filtered, profile.dir)

		_ = os.Remove(filtered)

		if err != nil {
			return nil, err
		}

		maps.Copy(percentages, modulePercentages)
	}

	return percentages, nil
}
