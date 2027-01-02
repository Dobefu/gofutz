# GoFutz

[![Go Version](https://img.shields.io/github/go-mod/go-version/Dobefu/gofutz)](https://golang.org/)
[![License](https://img.shields.io/github/license/Dobefu/gofutz)](https://golang.org/)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=Dobefu_gofutz&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=Dobefu_gofutz)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=Dobefu_gofutz&metric=coverage)](https://sonarcloud.io/summary/new_code?id=Dobefu_gofutz)
[![Go Report Card](https://goreportcard.com/badge/github.com/Dobefu/gofutz)](https://goreportcard.com/report/github.com/Dobefu/gofutz)

> **To Futz around** (verb): To engage in time-consuming, often tedious work on minor details or technical adjustments.

![GoFutz Dashboard](screenshot.png)

A Go test UI that watches your files and runs tests automatically.
Coverage is shown directly in the browser with syntax highlighting.

## Why use GoFutz?

When writing tests, checking for coverage can get tedious very quickly.
For me, I usually automate it with [Air](https://github.com/air-verse/air) or [Entr](https://github.com/eradman/entr).
But as the codebase grows, I either have to keep re-writing the command for each test I work on,
or I just run all tests and have to scroll back to see the coverage.

GoFutz allows you to just have a browser window open, click on the file you're
working on, and see the coverage update in real time.
No scrolling or re-running of commands needed.

## What it does

- Runs tests when you save Go files
- Shows live coverage in the browser, with covered and uncovered lines highlighted
- Filters files by status: all, running, passed, or failing
- Filters, wraps, and clears output; a clear applies to every open page
- Shows the connection status and reconnects automatically
- Marks `coverage.threshold` on the coverage bar

## Installation

```bash
go install github.com/Dobefu/gofutz@latest
```

## Usage

```bash
gofutz
```

This will run the application of the default port `7357`.
For a different port, the `--port` flag can be used.

Go to `http://localhost:7357` to view the test dashboard.

## Excluding files and directories

Generated code or vendored dependencies can be excluded, so they don't
show up in the dashboard, don't count toward coverage, and aren't tested.

Patterns can be set in a `.gofutz.yaml` file in the directory containing `go.mod`.
To create one with an empty configuration, run:

```bash
gofutz init
```

Then list the patterns to exclude:

```yaml
paths:
  exclude:
    - vendor/
    - "*.gen.go"
```

Patterns can also be passed on the command line with `--exclude`.
The flag can be repeated, and its patterns are added to the ones in the configuration file:

```bash
gofutz --exclude vendor/ --exclude '*.gen.go'
```

Use `-v` to log every excluded path while the dashboard collects its file list.

How patterns match:

- A pattern with a trailing slash (`vendor/`) only matches directories.
  Everything beneath a matching directory is excluded, and its packages aren't tested.
- A pattern without a slash (`*.gen.go`, `vendor`) matches the name of a file or
  directory at any depth.
- A pattern with a slash in the middle (`internal/tmp`) matches the path relative to the module root.
- A file pattern that ends in `.go` also excludes its test file,
  so `*.gen.go` also excludes `*.gen_test.go`.
- Files are excluded from the dashboard and from coverage totals.
  Go can't skip individual files, so the package a file is in is still tested.
- Patterns are relative to the directory containing `go.mod`, which is found by searching upward from the current directory.
- An invalid pattern is an error. A pattern that matches nothing prints a warning.

## CI mode

`gofutz ci` runs all tests once, without the dashboard, and exits with status 1
if the tests fail or were stopped, or if the coverage is below the threshold:

```bash
gofutz ci
```

Set the minimum coverage in `.gofutz.yaml`. A threshold of 0, the default,
turns the check off:

```yaml
coverage:
  threshold: 80
```

`--min-coverage` overrides the configuration file for one run. The `--exclude`
and `--test-flag` flags work with `ci` too. Ctrl+C stops the run.

To report the results to a CI system, write a JUnit XML report with `--junit`.
Each package is a test suite, and each test is a test case, with its output
attached when it fails. The report is written even when the run fails:

```bash
gofutz ci --junit test-results/junit.xml
```

Two more files can be written. `--coverprofile` writes the coverage in the
`go test -coverprofile` format, without the excluded files, so it matches the
numbers gofutz shows. It's empty after a failed run. `--test-report` writes the
raw `go test -json` output:

```bash
gofutz ci --coverprofile coverage.out --test-report test-report.out
```

## Extra go test flags

Flags for every `go test` run can be set in the `test` section of `.gofutz.yaml`:

```yaml
test:
  flags:
    - -race
    - -tags=integration
```

Flags can also be passed on the command line with `--test-flag`. The flag can be
repeated, and its flags are added after the ones in the configuration file. Use
`=` for flags that start with a dash:

```bash
gofutz --test-flag=-race --test-flag=-tags=integration
```

The flags come after the ones gofutz sets, so a flag such as `-timeout` overrides
gofutz's default of 30s. Flags that gofutz needs to read the results, `-json` and
`-coverprofile`, can't be set, and each flag must start with `-`.

## Coverage from other tools

Coverage from other tools, such as a browser test's JavaScript coverage, can
be counted with the Go coverage. The tests write an lcov file, and gofutz gives
the file's path in an environment variable. Add each file to the
`coverage.sources` list in `.gofutz.yaml`:

```
coverage:
  sources:
    - format: lcov
      env: JS_LCOV_OUT
```

On every `go test` run, gofutz creates an empty file for each source and sets
its `env` variable to that file's path. After a passing run, gofutz reads the
files. Each source file is shown like a Go file, with its code, its coverage
and its highlighted lines. The lines count toward the overall coverage, weighted
by their statements, as the Go statements do. A source file is skipped when
`paths.exclude` matches it.

Only the `lcov` format is supported. Its `DA` records are read as one statement
each, since lcov has no statement counts or columns.
