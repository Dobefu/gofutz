package testrunner

import (
	"encoding/xml"
	"strings"
	"testing"
)

// sampleJSON is go test -json output with a passing test, a failing test, a
// skipped test, and a package that doesn't build.
const sampleJSON = `{"Action":"run","Package":"example.com/a","Test":"TestPass"}
{"Action":"output","Package":"example.com/a","Test":"TestPass","Output":"=== RUN   TestPass\n"}
{"Action":"pass","Package":"example.com/a","Test":"TestPass","Elapsed":0.5}
{"Action":"run","Package":"example.com/a","Test":"TestFail"}
{"Action":"output","Package":"example.com/a","Test":"TestFail","Output":"    a_test.go:9: boom\n"}
{"Action":"fail","Package":"example.com/a","Test":"TestFail","Elapsed":0.1}
{"Action":"skip","Package":"example.com/a","Test":"TestSkip","Elapsed":0}
{"Action":"output","Package":"example.com/a","Output":"FAIL\n"}
{"Action":"fail","Package":"example.com/a","Elapsed":0.7}
{"Action":"build-output","ImportPath":"example.com/b [example.com/b.test]","Output":"# example.com/b\n"}
{"Action":"build-output","ImportPath":"example.com/b [example.com/b.test]","Output":"./b_test.go:3:1: syntax error\n"}
{"Action":"build-fail","ImportPath":"example.com/b [example.com/b.test]"}
not json at all
`

func TestJUnitReportCases(t *testing.T) {
	t.Parallel()

	report, err := JUnitReport(sampleJSON)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	var parsed junitSuites

	if err := xml.Unmarshal(report, &parsed); err != nil {
		t.Fatalf("the report is not valid XML: %s\n%s", err.Error(), report)
	}

	if len(parsed.Suites) != 2 {
		t.Fatalf("expected 2 suites, got %d", len(parsed.Suites))
	}

	a := parsed.Suites[0]

	if a.Name != "example.com/a" || a.Tests != 3 || a.Failures != 1 || a.Skipped != 1 {
		t.Fatalf("unexpected suite counts: %+v", a)
	}

	if a.Cases[1].Failure == nil || !strings.Contains(a.Cases[1].Failure.Text, "boom") {
		t.Fatalf("expected the failing test to carry its output, got %+v", a.Cases[1])
	}

	if a.Cases[2].Skipped == nil {
		t.Fatalf("expected the skipped test to be marked skipped")
	}

	b := parsed.Suites[1]

	if b.Name != "example.com/b" || b.Failures != 1 || b.Cases[0].Name != "package" {
		t.Fatalf("expected the build failure as a package case, got %+v", b)
	}

	if !strings.Contains(b.Cases[0].Failure.Text, "syntax error") {
		t.Fatalf("expected the build output in the failure, got %q", b.Cases[0].Failure.Text)
	}
}

func TestJUnitReportEmpty(t *testing.T) {
	t.Parallel()

	report, err := JUnitReport("")

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	var parsed junitSuites

	if err := xml.Unmarshal(report, &parsed); err != nil {
		t.Fatalf("the report is not valid XML: %s", err.Error())
	}

	if len(parsed.Suites) != 0 {
		t.Fatalf("expected no suites for an empty run, got %d", len(parsed.Suites))
	}
}
