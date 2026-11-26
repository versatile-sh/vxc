package host_test

import "testing"

func TestAsasalint(t *testing.T) {
	runHosted(t, "asasalint", "asasalint", map[string]any{})
	runHosted(t, "asasalint", "asasalintset", map[string]any{"exclude": []any{"^Any$", "Wrapf"}})
	runHosted(t, "asasalint", "asasalintbuiltin", map[string]any{"use-builtin-exclusions": false})
	if err := configureHosted("asasalint", map[string]any{"exclude": []any{"("}}); err == nil {
		t.Fatal("an invalid exclude pattern was accepted")
	}
}
