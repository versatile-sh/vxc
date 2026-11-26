package host_test

import "testing"

func TestEmbeddedstructfieldcheck(t *testing.T) {
	runHosted(t, "embeddedstructfieldcheck", "embeddedstructfieldcheck/a", map[string]any{})
	runHosted(t, "embeddedstructfieldcheck", "embeddedstructfieldcheck/b", map[string]any{})
}
