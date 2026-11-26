package host_test

import "testing"

func TestNlreturn(t *testing.T) {
	runHosted(t, "nlreturn", "nlreturn", map[string]any{})
	runHosted(t, "nlreturn", "nlreturnset", map[string]any{"block-size": 3})
}
