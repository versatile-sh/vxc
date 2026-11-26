package host_test

import "testing"

func TestDupword(t *testing.T) {
	runHosted(t, "dupword", "dupword", map[string]any{})
	runHosted(t, "dupword", "dupwordkeywords", map[string]any{"keywords": []any{"foo"}})
}
