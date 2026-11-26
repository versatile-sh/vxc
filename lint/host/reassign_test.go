package host_test

import "testing"

func TestReassign(t *testing.T) {
	runHosted(t, "reassign", "reassign", map[string]any{})
	runHosted(t, "reassign", "reassignset", map[string]any{"patterns": []any{"DefaultC.*"}})
	runHosted(t, "reassign", "reassignempty", map[string]any{"patterns": []any{}})
	if err := configureHosted("reassign", map[string]any{"patterns": []any{"("}}); err == nil {
		t.Fatal("an invalid pattern was accepted")
	}
}
