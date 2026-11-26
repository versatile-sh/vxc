package host_test

import "testing"

func TestThelper(t *testing.T) {
	off := map[string]any{"first": false, "name": false, "begin": false}
	runHosted(t, "thelper", "thelper", map[string]any{})
	runHosted(t, "thelper", "thelperset", map[string]any{"test": off})
	if err := configureHosted("thelper", map[string]any{"test": off, "benchmark": off, "tb": off, "fuzz": off}); err == nil {
		t.Fatal("thelper with every check off was accepted")
	}
}
