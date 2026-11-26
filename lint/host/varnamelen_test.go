package host_test

import "testing"

func TestVarnamelen(t *testing.T) {
	runHosted(t, "varnamelen", "varnamelen", map[string]any{})
}
