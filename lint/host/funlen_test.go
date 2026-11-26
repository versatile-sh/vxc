package host_test

import "testing"

func TestFunlen(t *testing.T) {
	runHosted(t, "funlen", "funlen", map[string]any{})
	runHosted(t, "funlen", "funlenset", map[string]any{"statements": 1, "lines": 1})
}
