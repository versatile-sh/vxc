package host_test

import "testing"

func TestGocognit(t *testing.T) {
	runHosted(t, "gocognit", "gocognit", map[string]any{})
	runHosted(t, "gocognit", "gocognitset", map[string]any{"min-complexity": 1})
}
