package testrunner

// LastRunFailed reports whether the latest run failed or was stopped. A run with
// no packages to test has not failed.
func (t *TestRunner) LastRunFailed() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.lastRunFailed
}
