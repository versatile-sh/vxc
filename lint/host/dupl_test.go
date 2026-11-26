package host_test

import "testing"

func TestDupl(t *testing.T) {
	runHosted(t, "dupl", "dupl", map[string]any{})
	runHosted(t, "dupl", "duplset", map[string]any{"threshold": 20})
}
