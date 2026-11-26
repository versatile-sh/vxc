package host_test

import "testing"

func TestTestifylint(t *testing.T) {
	runHosted(t, "testifylint", "testifylint", map[string]any{})
	runHosted(t, "testifylint", "testifylintmsg", map[string]any{})
	runHosted(t, "testifylint", "testifylintset", map[string]any{
		"disable-all": true, "enable": []any{"expected-actual"}, "expected-actual": map[string]any{"pattern": "^expected"},
	})
	for _, bad := range []map[string]any{
		{"enable": []any{"nosuch"}},
		{"expected-actual": map[string]any{"pattern": "("}},
		{"suite-extra-assert-call": map[string]any{"mode": "nosuch"}},
	} {
		if err := configureHosted("testifylint", bad); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}
