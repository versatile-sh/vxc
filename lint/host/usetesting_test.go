package host_test

import "testing"

func TestUsetesting(t *testing.T) {
	runHosted(t, "usetesting", "usetesting", map[string]any{})
	runHosted(t, "usetesting", "usetestingset", map[string]any{
		"os-create-temp": false, "os-mkdir-temp": false, "os-setenv": false, "os-temp-dir": true, "os-chdir": false,
		"context-background": true, "context-todo": true,
	})
}
