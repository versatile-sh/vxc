package host_test

import "testing"

func TestExhaustruct(t *testing.T) {
	runHosted(t, "exhaustruct", "exhaustruct", map[string]any{})
}
