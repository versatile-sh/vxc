package host_test

import "testing"

func TestFatcontext(t *testing.T) {
	runHosted(t, "fatcontext", "fatcontext", map[string]any{})
	runHosted(t, "fatcontext", "fatcontextset", map[string]any{
		"check-struct-pointers": true, "check-loops": false, "check-function-literals": false,
	})
}
