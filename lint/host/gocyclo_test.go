package host_test

import "testing"

func TestGocyclo(t *testing.T) {
	runHosted(t, "gocyclo", "gocyclo", map[string]any{})
	runHosted(t, "gocyclo", "gocycloset", map[string]any{"min-complexity": 1})
}
