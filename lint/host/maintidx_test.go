package host_test

import "testing"

func TestMaintidx(t *testing.T) {
	runHosted(t, "maintidx", "maintidx", map[string]any{})
	runHosted(t, "maintidx", "maintidxset", map[string]any{"under": 100})
}
