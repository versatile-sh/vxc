package host_test

import "testing"

func TestCyclop(t *testing.T) {
	runHosted(t, "cyclop", "cyclop", map[string]any{})
	runHosted(t, "cyclop", "cyclopset", map[string]any{"max-complexity": 1})
}
