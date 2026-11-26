package host_test

import "testing"

func TestPrealloc(t *testing.T) {
	runHosted(t, "prealloc", "prealloc", map[string]any{})
	runHosted(t, "prealloc", "preallocset", map[string]any{"simple": false, "range-loops": false, "for-loops": true})
}
