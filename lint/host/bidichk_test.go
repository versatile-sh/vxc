package host_test

import "testing"

func TestBidichk(t *testing.T) {
	runHosted(t, "bidichk", "bidichk", map[string]any{})
	runHosted(t, "bidichk", "bidichk", map[string]any{"left-to-right-override": false})
	runHosted(t, "bidichk", "bidichkset", map[string]any{"right-to-left-isolate": true, "left-to-right-override": false})
}
