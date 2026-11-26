package host_test

import "testing"

func TestWsl(t *testing.T) {
	runHosted(t, "wsl", "wsl", map[string]any{})
	runHosted(t, "wsl", "wslset", map[string]any{"allow-assign-and-anything": true})
}
