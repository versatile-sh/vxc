package host_test

import "testing"

func TestNilnil(t *testing.T) {
	runHosted(t, "nilnil", "nilnil", map[string]any{})
	runHosted(t, "nilnil", "nilnilset", map[string]any{"only-two": false, "detect-opposite": true, "checked-types": []any{"map"}})
	if err := configureHosted("nilnil", map[string]any{"checked-types": []any{"nosuch"}}); err == nil {
		t.Fatal("an unknown checked type was accepted")
	}
}
