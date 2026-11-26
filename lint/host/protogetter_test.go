package host_test

import "testing"

func TestProtogetter(t *testing.T) {
	runHosted(t, "protogetter", "protogetter/app", map[string]any{})
	runHosted(t, "protogetter", "protogetter/app/gen", map[string]any{})
}
