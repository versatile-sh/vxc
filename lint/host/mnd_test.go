package host_test

import "testing"

func TestMnd(t *testing.T) {
	runHosted(t, "mnd", "mnd", map[string]any{})
}
