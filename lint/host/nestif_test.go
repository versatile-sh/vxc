package host_test

import "testing"

func TestNestif(t *testing.T) {
	runHosted(t, "nestif", "nestif", map[string]any{})
	runHosted(t, "nestif", "nestifset", map[string]any{"min-complexity": 1})
}
