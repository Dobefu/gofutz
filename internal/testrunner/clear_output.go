package testrunner

// ClearOutput empties the output buffer.
func (t *TestRunner) ClearOutput() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.output = []string{}
}
