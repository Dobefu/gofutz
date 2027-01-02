package testrunner

import (
	"encoding/json"
	"encoding/xml"
	"strings"
)

// junitSuites is the root of a JUnit XML report. Each package is a suite.
type junitSuites struct {
	XMLName xml.Name     `xml:"testsuites"`
	Suites  []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Skipped  int         `xml:"skipped,attr"`
	Time     float64     `xml:"time,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	ClassName string        `xml:"classname,attr"`
	Time      float64       `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
	Skipped   *junitSkipped `xml:"skipped,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

type junitSkipped struct{}

// junitEvent is a "go test -json" event, with the import path that build
// events have instead of a package.
type junitEvent struct {
	TestEvent

	ImportPath string `json:"ImportPath"`
}

// junitBuilder collects the events of a run into suites.
type junitBuilder struct {
	suites          []*junitSuite
	suiteByPackage  map[string]*junitSuite
	outputByTest    map[string][]string
	outputByPackage map[string][]string
	failedPackages  map[string]bool
	failedCases     map[string]bool
}

// JUnitReport converts the raw "go test -json" output of a run into a JUnit XML
// report. Each package is a test suite, and each test is a test case. A package
// that fails without a failing test, such as one that doesn't build, gets a
// failing case named "package". Output that isn't JSON is ignored.
func JUnitReport(raw string) ([]byte, error) {
	builder := &junitBuilder{
		suites:          []*junitSuite{},
		suiteByPackage:  map[string]*junitSuite{},
		outputByTest:    map[string][]string{},
		outputByPackage: map[string][]string{},
		failedPackages:  map[string]bool{},
		failedCases:     map[string]bool{},
	}

	for line := range strings.SplitSeq(raw, "\n") {
		event, ok := parseJUnitEvent(line)

		if ok {
			builder.add(event)
		}
	}

	builder.finish()

	return builder.encode()
}

// parseJUnitEvent parses one line of output. It reports false for a line that
// isn't a "go test -json" event.
func parseJUnitEvent(line string) (TestEvent, bool) {
	if strings.TrimSpace(line) == "" {
		return TestEvent{}, false // nolint:exhaustruct_v5
	}

	var parsed junitEvent

	if err := json.Unmarshal([]byte(line), &parsed); err != nil || parsed.Action == "" {
		return TestEvent{}, false // nolint:exhaustruct_v5
	}

	event := parsed.TestEvent

	// Build output has an import path instead of a package, such as
	// "example.com/m [example.com/m.test]" for a test binary.
	if event.Package == "" {
		event.Package, _, _ = strings.Cut(parsed.ImportPath, " ")
	}

	return event, true
}

// suiteFor returns the suite of a package, and creates it on first use, so the
// suites are in the order their packages first appear.
func (b *junitBuilder) suiteFor(pkg string) *junitSuite {
	suite, ok := b.suiteByPackage[pkg]

	if !ok {
		suite = &junitSuite{Name: pkg} // nolint:exhaustruct_v5
		b.suiteByPackage[pkg] = suite
		b.suites = append(b.suites, suite)
	}

	return suite
}

// add handles one event.
func (b *junitBuilder) add(event TestEvent) {
	b.suiteFor(event.Package)

	switch event.Action {
	case "output", "build-output":
		b.addOutput(event)
	case "build-fail":
		b.failedPackages[event.Package] = true
	case "pass", "fail", "skip":
		b.addResult(event)
	}
}

func (b *junitBuilder) addOutput(event TestEvent) {
	if event.Test == "" {
		b.outputByPackage[event.Package] = append(b.outputByPackage[event.Package], event.Output)

		return
	}

	key := testKey(event)
	b.outputByTest[key] = append(b.outputByTest[key], event.Output)
}

func (b *junitBuilder) addResult(event TestEvent) {
	if event.Test == "" {
		b.suiteFor(event.Package).Time = event.Elapsed

		if event.Action == "fail" {
			b.failedPackages[event.Package] = true
		}

		return
	}

	testCase := junitCase{
		Name:      event.Test,
		ClassName: event.Package,
		Time:      event.Elapsed,
		Failure:   nil,
		Skipped:   nil,
	}

	switch event.Action {
	case "fail":
		testCase.Failure = &junitFailure{
			Message: "test failed",
			Text:    strings.Join(b.outputByTest[testKey(event)], ""),
		}
		b.failedCases[event.Package] = true
	case "skip":
		testCase.Skipped = &junitSkipped{}
	}

	suite := b.suiteFor(event.Package)
	suite.Cases = append(suite.Cases, testCase)
}

// finish adds the package-level failures and the counts of each suite.
func (b *junitBuilder) finish() {
	for _, suite := range b.suites {
		// A failed package without a failing test, such as a build error, is
		// reported as a failure of the package itself.
		if b.failedPackages[suite.Name] && !b.failedCases[suite.Name] {
			suite.Cases = append(suite.Cases, junitCase{
				Name:      "package",
				ClassName: suite.Name,
				Time:      0,
				Failure: &junitFailure{
					Message: "package failed",
					Text:    strings.Join(b.outputByPackage[suite.Name], ""),
				},
				Skipped: nil,
			})
		}

		suite.Tests = len(suite.Cases)

		for _, testCase := range suite.Cases {
			if testCase.Failure != nil {
				suite.Failures++
			}

			if testCase.Skipped != nil {
				suite.Skipped++
			}
		}
	}
}

// encode writes the suites as an XML document.
func (b *junitBuilder) encode() ([]byte, error) {
	root := junitSuites{
		XMLName: xml.Name{Space: "", Local: "testsuites"},
		Suites:  []junitSuite{},
	}

	for _, suite := range b.suites {
		root.Suites = append(root.Suites, *suite)
	}

	out, err := xml.MarshalIndent(root, "", "  ")

	if err != nil {
		return nil, err
	}

	return append(append([]byte(xml.Header), out...), '\n'), nil
}

func testKey(event TestEvent) string {
	return event.Package + "\x00" + event.Test
}
