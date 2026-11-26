package host_test

import "testing"

func TestGodox(t *testing.T) {
	runHosted(t, "godox", "godox", map[string]any{})
	runHosted(t, "godox", "godoxset", map[string]any{"keywords": []any{"NOTE"}})
}
