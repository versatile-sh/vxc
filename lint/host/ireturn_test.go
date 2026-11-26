package host_test

import "testing"

func TestIreturn(t *testing.T) {
	runHosted(t, "ireturn", "ireturn", map[string]any{})
}
