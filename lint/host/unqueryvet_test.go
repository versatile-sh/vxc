package host_test

import "testing"

func TestUnqueryvet(t *testing.T) {
	for _, dir := range []string{"alias", "basic", "concat", "format", "ign", "n1", "sb", "sqli", "subq", "txleak"} {
		runHosted(t, "unqueryvet", "unqueryvet/"+dir, map[string]any{})
	}
}
