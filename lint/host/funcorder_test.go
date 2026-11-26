package host_test

import "testing"

func TestFuncorder(t *testing.T) {
	runHosted(t, "funcorder", "funcorder", map[string]any{})
}
