package migrate

import (
	"slices"
	"testing"
)

func TestDeprecationsWarnAsGolangciLintDoes(t *testing.T) {
	cases := []struct {
		version, value any
		warn           bool
	}{
		{"2", "x", true},
		{2, "x", true},
		{"2", 5, true},
		{"2", true, true},
		{"2", "", false},
		{"2", nil, false},
		{"2", []any{"a"}, false},
		{"1", "x", false},
		{nil, "x", false},
	}
	for _, c := range cases {
		m := map[string]any{"linters": map[string]any{"settings": map[string]any{"goconst": map[string]any{"ignore-strings": c.value}}}}
		if c.version != nil {
			m["version"] = c.version
		}
		got := deprecations(m)
		if want := c.warn; slices.Equal(got, []string{GoconstIgnoreStrings}) != want || (!want && got != nil) {
			t.Errorf("version %#v, ignore-strings %#v: %q, want a warning: %t", c.version, c.value, got, want)
		}
	}
}
