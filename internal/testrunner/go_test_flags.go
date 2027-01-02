package testrunner

// SetGoTestFlags sets the extra flags that are passed to every go test run.
func (t *TestRunner) SetGoTestFlags(flags []string) {
	t.mu.Lock()
	t.goTestFlags = flags
	t.mu.Unlock()
}

// getGoTestFlags gets the extra flags that are passed to every go test run.
func (t *TestRunner) getGoTestFlags() []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	return append([]string{}, t.goTestFlags...)
}
