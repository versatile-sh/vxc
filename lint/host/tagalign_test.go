package host_test

import "testing"

func TestTagalign(t *testing.T) {
	runHosted(t, "tagalign", "tagalign", map[string]any{})
	runHosted(t, "tagalign", "tagalignset", map[string]any{"sort": false})
}
