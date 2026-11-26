package host_test

import "testing"

func TestInterfacebloat(t *testing.T) {
	runHosted(t, "interfacebloat", "interfacebloat", map[string]any{})
	runHosted(t, "interfacebloat", "interfacebloatset", map[string]any{"max": 1})
}
