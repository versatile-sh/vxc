package host_test

import "testing"

func TestGoconst(t *testing.T) {
	runHosted(t, "goconst", "goconst", map[string]any{})
	runHosted(t, "goconst", "goconstset", map[string]any{
		"min-len": 2, "min-occurrences": 2, "match-constant": false, "numbers": true, "min": 2, "max": 9,
		"ignore-calls": false, "exclude-types": []any{"Return"}, "find-duplicates": true,
	})
	if err := configureHosted("goconst", map[string]any{"exclude-types": []any{"Nope"}}); err == nil {
		t.Fatal("an unknown exclude type was accepted")
	}
	runHosted(t, "goconst", "goconstcall", map[string]any{"ignore-calls": false, "exclude-types": []any{"Call"}})
	runHosted(t, "goconst", "goconstquote", map[string]any{})
	runHosted(t, "goconst", "goconstignore", map[string]any{"ignore-calls": false, "ignore-strings": "callme"})
	for _, name := range []string{"return", "CALL", "compositelit", "CompositeLit"} {
		if err := configureHosted("goconst", map[string]any{"exclude-types": []any{name}}); err != nil {
			t.Fatalf("exclude type %q: %v", name, err)
		}
	}
}
