package host_test

import "testing"

func TestInamedparam(t *testing.T) {
	runHosted(t, "inamedparam", "inamedparam", map[string]any{})
	runHosted(t, "inamedparam", "inamedparamskip", map[string]any{"skip-single-param": true})
}
