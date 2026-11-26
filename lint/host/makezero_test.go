package host_test

import "testing"

func TestMakezero(t *testing.T) {
	runHosted(t, "makezero", "makezero", map[string]any{})
	runHosted(t, "makezero", "makezeroalways", map[string]any{"always": true})
}
