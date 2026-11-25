package host_test

import "testing"

func TestForbidigo(t *testing.T) {
	runHosted(t, "forbidigo", "forbidigo", map[string]any{})
	runHosted(t, "forbidigo", "forbidigoset", map[string]any{
		"forbid": []any{
			map[string]any{"pattern": `^fmt\.Println$`, "msg": "no prints"},
			map[string]any{"pattern": `^strings\.ToUpper$`, "pkg": `^strings$`},
			map[string]any{"pattern": `^strings\.ToLower$`, "pkg": `^nope$`},
			`^println(# builtin print)?$`,
		},
		"exclude-godoc-examples": false,
		"analyze-types":          true,
	})
	for _, bad := range []any{map[string]any{"pattern": "("}, map[string]any{"pattern": "x", "nope": 1}, map[string]any{"msg": "m"}} {
		if err := configureHosted("forbidigo", map[string]any{"forbid": []any{bad}}); err == nil {
			t.Errorf("forbid entry %v was accepted", bad)
		}
	}
}
